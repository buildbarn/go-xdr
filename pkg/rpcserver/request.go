package rpcserver

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"

	"github.com/buildbarn/go-xdr/pkg/protocols/rpcv2"
	"github.com/buildbarn/go-xdr/pkg/wire"
)

// maximumAuthBodySizeBytes is the maximum size of the bodies of
// credentials and verifiers. More details: RFC 5531, section 8.2.
const maximumAuthBodySizeBytes = 400

// request holds all state associated with processing a single request.
// Instances are pooled, so that buffers can be reused.
type request struct {
	recordMarkingReader

	// The RPC message header, optionally followed by parameters.
	buffer []byte

	// Passed to the authenticator by reference.
	credentials rpcv2.OpaqueAuth
	verifier    rpcv2.OpaqueAuth

	// The reply, including the record marker.
	reply wire.Encoder
}

var requestPool = sync.Pool{
	New: func() any { return &request{} },
}

func newRequest(reader io.Reader) *request {
	r := requestPool.Get().(*request)
	r.recordMarkingReader = recordMarkingReader{reader: reader}
	r.buffer = r.buffer[:0]
	r.reply.Reset()
	return r
}

// release the request, so that its buffers can be used by others.
func (r *request) release() {
	poison(r.buffer)
	poison(r.reply.Bytes())

	r.recordMarkingReader = recordMarkingReader{}
	r.credentials = rpcv2.OpaqueAuth{}
	r.verifier = rpcv2.OpaqueAuth{}
	requestPool.Put(r)
}

func (r *request) readIntoBuffer(sizeBytes int) error {
	start := len(r.buffer)
	r.buffer = slices.Grow(r.buffer, sizeBytes)[:start+sizeBytes]
	_, err := io.ReadFull(&r.recordMarkingReader, r.buffer[start:])
	return err
}

func (r *request) getUint32(offset int) uint32 {
	return binary.BigEndian.Uint32(r.buffer[offset:])
}

// readAuthBody reads the remainder of an opaque_auth of which the
// flavor and length are at the end of the buffer, and any data following
// it.
func (r *request) readAuthBody(followingSizeBytes int) error {
	sizeBytes := r.getUint32(len(r.buffer) - 4)
	if sizeBytes > maximumAuthBodySizeBytes {
		return fmt.Errorf("size of %d bytes exceeds opaque_auth.body's maximum of %d bytes", sizeBytes, maximumAuthBodySizeBytes)
	}
	return r.readIntoBuffer((int(sizeBytes)+3)&^3 + followingSizeBytes)
}

// readHeader reads the RPC message header, leaving any parameters unread.
// It returns io.EOF if the connection was closed before the start of the
// message.
func (r *request) readHeader() (xid uint32, callBody rpcv2.CallBody, err error) {
	// XID and message type.
	if err := r.readIntoBuffer(8); err != nil {
		return 0, rpcv2.CallBody{}, err
	}
	switch messageType := rpcv2.MsgType(r.getUint32(4)); messageType {
	case rpcv2.CALL:
	case rpcv2.REPLY:
		return 0, rpcv2.CallBody{}, errors.New("RPC message is not of type CALL")
	default:
		return 0, rpcv2.CallBody{}, fmt.Errorf("discriminant rpc_msg.body.mtype has unknown value %d", messageType)
	}

	// RPC version, program, version, procedure, and the flavor and
	// length of the credentials. Then the credentials' body,
	// followed by the flavor and length of the verifier. Then the
	// verifier's body.
	if err := r.readIntoBuffer(24); err != nil {
		return 0, rpcv2.CallBody{}, err
	}
	if err := r.readAuthBody(8); err != nil {
		return 0, rpcv2.CallBody{}, err
	}
	if err := r.readAuthBody(0); err != nil {
		return 0, rpcv2.CallBody{}, err
	}

	d := wire.NewDecoder(r.buffer)
	message := rpcv2.DecodeRpcMsg(&d)
	if err := d.Finish(); err != nil {
		return 0, rpcv2.CallBody{}, err
	}
	callBody, _ = message.Body.AsCALL()
	return message.Xid, callBody, nil
}

// readParameters reads all parameters into memory. The buffer only
// grows as data arrives, so that clients cannot trigger large
// allocations by merely announcing large records.
func (r *request) readParameters(maximumSizeBytes int) ([]byte, error) {
	headerSizeBytes := len(r.buffer)
	for !r.done() {
		if err := r.maybeReadRecordMarker(); err != nil {
			return nil, err
		}
		if r.bytesInFragment > maximumSizeBytes-(len(r.buffer)-headerSizeBytes) {
			return nil, fmt.Errorf("parameters exceed maximum size of %d bytes", maximumSizeBytes)
		}
		available := cap(r.buffer) - len(r.buffer)
		if err := r.readIntoBuffer(min(r.bytesInFragment, max(available, len(r.buffer), 4096))); err != nil {
			return nil, err
		}
	}
	return r.buffer[headerSizeBytes:], nil
}

// startReply starts writing a reply, leaving space for the record marker.
func (r *request) startReply(xid uint32) rpcv2.ReplyBodyWriter {
	r.reply.Zero(recordMarkerSizeBytes)
	message := rpcv2.NewRpcMsgWriter(&r.reply)
	message.SetXid(xid)
	return message.Body().REPLY()
}

// startAcceptedReply starts writing a reply for a request that passed
// authentication.
func (r *request) startAcceptedReply(xid uint32, verifier rpcv2.OpaqueAuth) rpcv2.AcceptedReplyDataWriter {
	acceptedReply := r.startReply(xid).MSG_ACCEPTED()
	acceptedReply.Verf().WriteValue(verifier)
	return acceptedReply.AfterVerf().ReplyData()
}

// writeReply writes a completed reply to the connection.
func (r *request) writeReply(w io.Writer) error {
	reply := r.reply.Bytes()
	binary.BigEndian.PutUint32(reply, uint32(len(reply)-recordMarkerSizeBytes)|0x80000000)
	_, err := w.Write(reply[:len(reply):len(reply)])
	return err
}
