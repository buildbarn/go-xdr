package rpcserver_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"testing"

	"github.com/buildbarn/go-xdr/internal/mock"
	"github.com/buildbarn/go-xdr/pkg/protocols/nfsv4"
	"github.com/buildbarn/go-xdr/pkg/protocols/rpcv2"
	"github.com/buildbarn/go-xdr/pkg/rpcserver"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"

	"go.uber.org/mock/gomock"
)

func TestServer(t *testing.T) {
	ctrl := gomock.NewController(t)

	service := mock.NewMockService(ctrl)
	authenticator := mock.NewMockAuthenticator(ctrl)
	s := rpcserver.NewServer(map[uint32]rpcserver.Service{
		123: service.Call,
	}, authenticator, 1<<20)

	// As bodies refer to the request, they are never nil.
	noAuth := &rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_NONE, Body: []byte{}}

	t.Run("EOF", func(t *testing.T) {
		// It's valid for a client to close the connection
		// without sending any requests.
		w := mock.NewMockWriter(ctrl)
		require.NoError(t, s.HandleConnection(bytes.NewBuffer(nil), w))
	})

	t.Run("TruncatedRecordMarker", func(t *testing.T) {
		// The transmission should start with four bytes
		// containing the record marker. Sending fewer bytes
		// than this is incorrect.
		w := mock.NewMockWriter(ctrl)
		require.Equal(
			t,
			io.ErrUnexpectedEOF,
			s.HandleConnection(bytes.NewBuffer([]byte{
				0x12,
			}), w),
		)
	})

	t.Run("EOFAfterRecordMarker", func(t *testing.T) {
		// The record marker indicates that 256 bytes of data
		// should be provided. In practice, no data was
		// returned.
		w := mock.NewMockWriter(ctrl)
		require.Equal(
			t,
			io.ErrUnexpectedEOF,
			s.HandleConnection(bytes.NewBuffer([]byte{
				0x80, 0x00, 0x01, 0x00,
			}), w),
		)
	})

	t.Run("EmptyRecord", func(t *testing.T) {
		// The payload should be an rpc_msg, so we can't have
		// zero sized records.
		w := mock.NewMockWriter(ctrl)
		require.Equal(
			t,
			errors.New("attempted to read beyond end of record"),
			s.HandleConnection(bytes.NewBuffer([]byte{
				0x80, 0x00, 0x00, 0x00,
			}), w),
		)
	})

	t.Run("InvalidMessageType", func(t *testing.T) {
		// Payload with an unknown message type.
		w := mock.NewMockWriter(ctrl)
		require.Equal(
			t,
			errors.New("discriminant rpc_msg.body.mtype has unknown value 3"),
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x01, 0x00,
				// XID.
				0x97, 0x76, 0x78, 0x21,
				// Unknown msg_type value.
				0x00, 0x00, 0x00, 0x03,
			}), w),
		)
	})

	t.Run("MessageTypeReply", func(t *testing.T) {
		// Attempted to send a REPLY message to a server. This
		// is invalid, as we should see CALL messages instead.
		w := mock.NewMockWriter(ctrl)
		require.Equal(
			t,
			errors.New("RPC message is not of type CALL"),
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x00, 0x18,
				// xid.
				0x97, 0x76, 0x78, 0x21,
				// body.msg_type == REPLY.
				0x00, 0x00, 0x00, 0x01,
				// body.rbody.reply_stat == MSG_DENIED.
				0x00, 0x00, 0x00, 0x01,
				// body.rbody.rreply.reject_stat == RPC_MISMATCH.
				0x00, 0x00, 0x00, 0x00,
				// body.rbody.rreply.mismatch_info.low == 2.
				0x00, 0x00, 0x00, 0x02,
				// body.rbody.rreply.mismatch_info.high == 2.
				0x00, 0x00, 0x00, 0x02,
			}), w),
		)
	})

	t.Run("InvalidRPCVersion", func(t *testing.T) {
		// Send a request that uses RPC version 3. This should
		// cause us to return an RPC_MISMATCH response.
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write([]byte{
			// Record marker.
			0x80, 0x00, 0x00, 0x18,
			// xid.
			0xa3, 0x26, 0x71, 0xfc,
			// body.msg_type == REPLY.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.reply_stat == MSG_DENIED.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.rreply.reject_stat == RPC_MISMATCH.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.rreply.mismatch_info.low == 2.
			0x00, 0x00, 0x00, 0x02,
			// body.rbody.rreply.mismatch_info.high == 2.
			0x00, 0x00, 0x00, 0x02,
		}).Return(28, nil)

		require.Equal(
			t,
			nil,
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x00, 0x30,
				// xid.
				0xa3, 0x26, 0x71, 0xfc,
				// body.msg_type == CALL.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.rpcvers == 3.
				0x00, 0x00, 0x00, 0x03,
				// body.cbody.prog == 10.
				0x00, 0x00, 0x00, 0x0a,
				// body.cbody.vers == 7.
				0x00, 0x00, 0x00, 0x07,
				// body.cbody.proc == 4.
				0x00, 0x00, 0x00, 0x04,
				// body.cbody.cred.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.cred.body.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.body.
				0x00, 0x00, 0x00, 0x00,
				// Some payload that follows.
				0xb3, 0x83, 0x19, 0x90, 0x0a, 0xe0, 0xf1, 0x2a,
			}), w),
		)
	})

	t.Run("Unauthenticated", func(t *testing.T) {
		// Let the authenticator reject the RPC.
		authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return nil, rpcv2.OpaqueAuth{}, rpcv2.AUTH_BADCRED
			})
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write([]byte{
			// Record marker.
			0x80, 0x00, 0x00, 0x14,
			// xid.
			0xc2, 0xa7, 0xfb, 0xc6,
			// body.msg_type == REPLY.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.reply_stat == MSG_DENIED.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.rreply.reject_stat == AUTH_ERROR.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.rreply.stat == AUTH_BADCRED.
			0x00, 0x00, 0x00, 0x01,
		}).Return(24, nil)

		require.Equal(
			t,
			nil,
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x00, 0x30,
				// xid.
				0xc2, 0xa7, 0xfb, 0xc6,
				// body.msg_type == CALL.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.rpcvers == 2.
				0x00, 0x00, 0x00, 0x02,
				// body.cbody.prog == 10.
				0x00, 0x00, 0x00, 0x0a,
				// body.cbody.vers == 7.
				0x00, 0x00, 0x00, 0x07,
				// body.cbody.proc == 4.
				0x00, 0x00, 0x00, 0x04,
				// body.cbody.cred.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.cred.body.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.body.
				0x00, 0x00, 0x00, 0x00,
				// Some payload that follows.
				0xb3, 0x83, 0x19, 0x90, 0x0a, 0xe0, 0xf1, 0x2a,
			}), w),
		)
	})

	t.Run("ProgramUnavailable", func(t *testing.T) {
		// Sending an RPC for an unknown program number should
		// cause us to return PROG_UNAVAIL.
		authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return ctx, rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_NONE}, rpcv2.AUTH_OK
			})
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write([]byte{
			// Record marker.
			0x80, 0x00, 0x00, 0x18,
			// xid.
			0x99, 0x12, 0x0f, 0xdc,
			// body.msg_type == REPLY.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.reply_stat == MSG_ACCEPTED.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.verf.flavor == AUTH_NONE.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.verf.body.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.stat == PROG_UNAVAIL.
			0x00, 0x00, 0x00, 0x01,
		}).Return(28, nil)

		require.Equal(
			t,
			nil,
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x00, 0x30,
				// xid.
				0x99, 0x12, 0x0f, 0xdc,
				// body.msg_type == CALL.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.rpcvers == 2.
				0x00, 0x00, 0x00, 0x02,
				// body.cbody.prog == 10.
				0x00, 0x00, 0x00, 0x0a,
				// body.cbody.vers == 7.
				0x00, 0x00, 0x00, 0x07,
				// body.cbody.proc == 4.
				0x00, 0x00, 0x00, 0x04,
				// body.cbody.cred.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.cred.body.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.body.
				0x00, 0x00, 0x00, 0x00,
				// Some payload that follows.
				0xb3, 0x83, 0x19, 0x90, 0x0a, 0xe0, 0xf1, 0x2a,
			}), w),
		)
	})

	t.Run("Success", func(t *testing.T) {
		// Simulate the case where two valid requests are
		// transmitted. Both these requests should trigger a
		// call into the Service. Because the requests may be
		// handled in parallel, responses can be written in any
		// order.
		mockContext1 := mock.NewMockContext(ctrl)
		authenticator.EXPECT().Authenticate(gomock.Any(), &rpcv2.OpaqueAuth{
			Flavor: rpcv2.AUTH_SHORT,
			Body:   []byte{0xe6, 0xda, 0x1d, 0x8d, 0x27, 0x35, 0xa1, 0xf2},
		}, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return mockContext1, rpcv2.OpaqueAuth{
					Flavor: rpcv2.AUTH_SHORT,
					Body:   []byte{0x24, 0x3e, 0xa5, 0xeb, 0xa1, 0x91, 0x78, 0x7d},
				}, rpcv2.AUTH_OK
			})
		service.EXPECT().Call(mockContext1, uint32(7), uint32(4), gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
				require.Equal(t, []byte{0xb3, 0x83, 0x19, 0x90, 0x0a, 0xe0, 0xf1, 0x2a}, parameters)
				rpcv2.NewAcceptedReplyDataWriter(replyData).SUCCESS([0]byte{})
				replyData.FixedLengthOpaque([]byte{0x44, 0xe5, 0x33, 0x30, 0xa5, 0xf4, 0x75, 0xbb})
				return nil
			})
		mockContext2 := mock.NewMockContext(ctrl)
		authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return mockContext2, rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_NONE}, rpcv2.AUTH_OK
			})
		service.EXPECT().Call(mockContext2, uint32(3), uint32(9), gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
				require.Equal(t, []byte{0xa9, 0x73, 0x1c, 0xfa, 0xfe, 0x16, 0xe0, 0x81}, parameters)
				rpcv2.NewAcceptedReplyDataWriter(replyData).SUCCESS([0]byte{})
				replyData.FixedLengthOpaque([]byte{0x26, 0xb5, 0x37, 0xb0, 0xe4, 0xf4, 0x6a, 0x84})
				return nil
			})
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write([]byte{
			// Record marker.
			0x80, 0x00, 0x00, 0x28,
			// xid.
			0x44, 0xe5, 0x33, 0x30,
			// body.msg_type == REPLY.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.reply_stat == MSG_ACCEPTED.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.verf.flavor == AUTH_SHORT.
			0x00, 0x00, 0x00, 0x02,
			// body.rbody.areply.verf.body.
			0x00, 0x00, 0x00, 0x08,
			0x24, 0x3e, 0xa5, 0xeb, 0xa1, 0x91, 0x78, 0x7d,
			// body.rbody.areply.stat == PROG_UNAVAIL.
			0x00, 0x00, 0x00, 0x00,
			// Return value.
			0x44, 0xe5, 0x33, 0x30, 0xa5, 0xf4, 0x75, 0xbb,
		}).Return(36, nil)
		w.EXPECT().Write([]byte{
			// Record marker.
			0x80, 0x00, 0x00, 0x20,
			// xid.
			0x35, 0x91, 0xaa, 0x5a,
			// body.msg_type == REPLY.
			0x00, 0x00, 0x00, 0x01,
			// body.rbody.reply_stat == MSG_ACCEPTED.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.verf.flavor == AUTH_NONE.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.verf.body.
			0x00, 0x00, 0x00, 0x00,
			// body.rbody.areply.stat == PROG_UNAVAIL.
			0x00, 0x00, 0x00, 0x00,
			// Return value.
			0x26, 0xb5, 0x37, 0xb0, 0xe4, 0xf4, 0x6a, 0x84,
		}).Return(36, nil)

		require.Equal(
			t,
			nil,
			s.HandleConnection(bytes.NewBuffer([]byte{
				// Record marker.
				0x80, 0x00, 0x00, 0x38,
				// xid.
				0x44, 0xe5, 0x33, 0x30,
				// body.msg_type == CALL.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.rpcvers == 2.
				0x00, 0x00, 0x00, 0x02,
				// body.cbody.prog == 123.
				0x00, 0x00, 0x00, 0x7b,
				// body.cbody.vers == 7.
				0x00, 0x00, 0x00, 0x07,
				// body.cbody.proc == 4.
				0x00, 0x00, 0x00, 0x04,
				// body.cbody.cred.flavor == AUTH_SHORT,
				0x00, 0x00, 0x00, 0x02,
				// body.cbody.cred.body.
				0x00, 0x00, 0x00, 0x08,
				0xe6, 0xda, 0x1d, 0x8d, 0x27, 0x35, 0xa1, 0xf2,
				// body.cbody.verf.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.body.
				0x00, 0x00, 0x00, 0x00,
				// Some payload that follows.
				0xb3, 0x83, 0x19, 0x90, 0x0a, 0xe0, 0xf1, 0x2a,

				// Record marker.
				0x80, 0x00, 0x00, 0x30,
				// xid.
				0x35, 0x91, 0xaa, 0x5a,
				// body.msg_type == CALL.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.rpcvers == 2.
				0x00, 0x00, 0x00, 0x02,
				// body.cbody.prog == 123.
				0x00, 0x00, 0x00, 0x7b,
				// body.cbody.vers == 3.
				0x00, 0x00, 0x00, 0x03,
				// body.cbody.proc == 9.
				0x00, 0x00, 0x00, 0x09,
				// body.cbody.cred.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.cred.body.
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.flavor == AUTH_NONE,
				0x00, 0x00, 0x00, 0x00,
				// body.cbody.verf.body.
				0x00, 0x00, 0x00, 0x00,
				// Some payload that follows.
				0xa9, 0x73, 0x1c, 0xfa, 0xfe, 0x16, 0xe0, 0x81,
			}), w),
		)
	})

	t.Run("WithoutReturnValue", func(t *testing.T) {
		for expected, write := range map[string]func(w rpcv2.AcceptedReplyDataWriter){
			"\x00\x00\x00\x00": func(w rpcv2.AcceptedReplyDataWriter) { w.SUCCESS([0]byte{}) },
			"\x00\x00\x00\x03": func(w rpcv2.AcceptedReplyDataWriter) { w.Default(rpcv2.PROC_UNAVAIL) },
			"\x00\x00\x00\x02\x00\x00\x00\x03\x00\x00\x00\x04": func(w rpcv2.AcceptedReplyDataWriter) {
				w.PROG_MISMATCH(rpcv2.AcceptedReplyDataMismatchInfo{Low: 3, High: 4})
			},
		} {
			authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
				DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
					return ctx, rpcv2.OpaqueAuth{}, rpcv2.AUTH_OK
				})
			service.EXPECT().Call(gomock.Any(), uint32(1), uint32(1), []byte{}, gomock.Any()).
				DoAndReturn(func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
					write(rpcv2.NewAcceptedReplyDataWriter(replyData))
					return nil
				})
			w := mock.NewMockWriter(ctrl)
			w.EXPECT().Write(gomock.Any()).DoAndReturn(func(p []byte) (int, error) {
				reply := append([]byte{
					0x80, 0x00, 0x00, byte(0x14 + len(expected)), // Record marker.
					0x00, 0x00, 0x00, 0x01, // XID.
					0x00, 0x00, 0x00, 0x01, // REPLY.
					0x00, 0x00, 0x00, 0x00, // MSG_ACCEPTED.
					0x00, 0x00, 0x00, 0x00, // AUTH_NONE verifier.
					0x00, 0x00, 0x00, 0x00,
				}, expected...)
				require.Equal(t, reply, p)
				require.Equal(t, len(p), cap(p))
				return len(p), nil
			})
			require.NoError(t, s.HandleConnection(bytes.NewReader(emptyCall), w))
		}
	})

	t.Run("ServiceError", func(t *testing.T) {
		// Errors returned by services should cause the
		// connection to be terminated without sending a reply.
		authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return ctx, rpcv2.OpaqueAuth{}, rpcv2.AUTH_OK
			})
		service.EXPECT().Call(gomock.Any(), uint32(1), uint32(1), []byte{}, gomock.Any()).Return(io.ErrNoProgress)
		require.Equal(t, io.ErrNoProgress, s.HandleConnection(bytes.NewReader(emptyCall), mock.NewMockWriter(ctrl)))
	})

	t.Run("ReplySizes", func(t *testing.T) {
		// As buffers are reused, replies should not contain data
		// belonging to previous ones, regardless of their size.
		r := mock.NewMockReader(ctrl)
		w := mock.NewMockWriter(ctrl)
		requestReady := make(chan struct{})
		close(requestReady)
		sizes := []int{0, 32, 1 << 20, 32, 4095, 4096, 4097, 0}
		authenticator.EXPECT().Authenticate(gomock.Any(), noAuth, noAuth).
			DoAndReturn(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
				return ctx, rpcv2.OpaqueAuth{}, rpcv2.AUTH_OK
			}).Times(len(sizes))

		for i, size := range sizes {
			request := bytes.Clone(emptyCall)
			binary.BigEndian.PutUint32(request[4:], uint32(i+1))
			ready := requestReady
			r.EXPECT().Read(gomock.Any()).DoAndReturn(func(p []byte) (int, error) {
				// Send the next request after the previous reply.
				<-ready
				return copy(p, request), nil
			})

			data := bytes.Repeat([]byte{byte(i + 1)}, size)
			service.EXPECT().Call(gomock.Any(), uint32(1), uint32(1), []byte{}, gomock.Any()).
				DoAndReturn(func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
					rpcv2.NewAcceptedReplyDataWriter(replyData).SUCCESS([0]byte{})
					copy(replyData.Reserve(len(data)), data)
					return nil
				})

			reply := []byte{
				0x00, 0x00, 0x00, 0x00, // Record marker, set below.
				0x00, 0x00, 0x00, 0x00, // XID, set below.
				0x00, 0x00, 0x00, 0x01, // REPLY.
				0x00, 0x00, 0x00, 0x00, // MSG_ACCEPTED.
				0x00, 0x00, 0x00, 0x00, // AUTH_NONE verifier.
				0x00, 0x00, 0x00, 0x00,
				0x00, 0x00, 0x00, 0x00, // SUCCESS.
			}
			binary.BigEndian.PutUint32(reply, uint32(24+len(data))|0x80000000)
			binary.BigEndian.PutUint32(reply[4:], uint32(i+1))
			reply = append(reply, data...)
			nextRequestReady := make(chan struct{})
			w.EXPECT().Write(gomock.Any()).DoAndReturn(func(p []byte) (int, error) {
				defer close(nextRequestReady)
				require.Equal(t, reply, p)
				require.Equal(t, len(p), cap(p))
				return len(p), nil
			})
			requestReady = nextRequestReady
		}
		r.EXPECT().Read(gomock.Any()).Return(0, io.EOF)

		require.NoError(t, s.HandleConnection(r, w))
	})
}

// emptyCall is a request without any parameters.
var emptyCall = []byte{
	0x80, 0x00, 0x00, 0x28, // Record marker.
	0x00, 0x00, 0x00, 0x01, // XID.
	0x00, 0x00, 0x00, 0x00, // CALL.
	0x00, 0x00, 0x00, 0x02, // RPC version.
	0x00, 0x00, 0x00, 0x7b, // Program.
	0x00, 0x00, 0x00, 0x01, // Program version.
	0x00, 0x00, 0x00, 0x01, // Procedure.
	0x00, 0x00, 0x00, 0x00, // AUTH_NONE credentials.
	0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, // AUTH_NONE verifier.
	0x00, 0x00, 0x00, 0x00,
}

// echoProgram returns the tag and minor version of the request.
type echoProgram struct{}

func (echoProgram) NfsV4Nfsproc4Null(ctx context.Context) error { return nil }

func (echoProgram) NfsV4Nfsproc4Compound(ctx context.Context, arguments nfsv4.Compound4args, w nfsv4.Compound4resWriter) error {
	w.SetStatus(nfsv4.Nfsstat4(arguments.Minorversion))
	w.Tag(arguments.Tag)
	w.AfterTag().Resarray()
	return nil
}

// newRecord places a message in a record consisting of one or more
// fragments.
func newRecord(message []byte, maximumFragmentSizeBytes int) []byte {
	var record []byte
	for {
		fragment := message[:min(len(message), maximumFragmentSizeBytes)]
		message = message[len(fragment):]
		header := uint32(len(fragment))
		if len(message) == 0 {
			header |= 0x80000000
		}
		record = append(binary.BigEndian.AppendUint32(record, header), fragment...)
		if len(message) == 0 {
			return record
		}
	}
}

func newCall(xid, proc uint32, writeArguments func(e *wire.Encoder), maximumFragmentSizeBytes int) []byte {
	e := wire.NewEncoder(nil)
	message := rpcv2.NewRpcMsgWriter(e)
	message.SetXid(xid)
	message.Body().CALL().WriteValue(rpcv2.CallBody{
		Rpcvers: 2,
		Prog:    nfsv4.NFS4_PROGRAM_PROGRAM_NUMBER,
		Vers:    4,
		Proc:    proc,
	})
	if writeArguments != nil {
		writeArguments(e)
	}
	return newRecord(e.Bytes(), maximumFragmentSizeBytes)
}

// writeCompound returns a function for writing the arguments of a
// COMPOUND call that does not contain any operations.
func writeCompound(tag string, minorVersion uint32) func(e *wire.Encoder) {
	return func(e *wire.Encoder) {
		w := nfsv4.NewCompound4argsWriter(e)
		w.Tag([]byte(tag))
		remainder := w.AfterTag()
		remainder.SetMinorversion(minorVersion)
		remainder.Argarray()
	}
}

func newEchoServer(maximumParametersSizeBytes int) *rpcserver.Server {
	return rpcserver.NewServer(map[uint32]rpcserver.Service{
		nfsv4.NFS4_PROGRAM_PROGRAM_NUMBER: nfsv4.NewNfs4ProgramService(echoProgram{}),
	}, rpcserver.AllowAuthenticator, maximumParametersSizeBytes)
}

// readReply reads a reply, returning its header, and the return value
// that follows.
func readReply(t *testing.T, r io.Reader) (rpcv2.RpcMsg, []byte) {
	var header [4]byte
	_, err := io.ReadFull(r, header[:])
	require.NoError(t, err)
	record := make([]byte, binary.BigEndian.Uint32(header[:])&^0x80000000)
	_, err = io.ReadFull(r, record)
	require.NoError(t, err)
	d := wire.NewDecoder(record)
	message := rpcv2.DecodeRpcMsg(&d)
	require.NoError(t, d.Err())
	return message, d.Rest()
}

func getAcceptedReply(t *testing.T, message rpcv2.RpcMsg) rpcv2.AcceptedReply {
	replyBody, ok := message.Body.AsREPLY()
	require.True(t, ok)
	acceptedReply, ok := replyBody.AsMSG_ACCEPTED()
	require.True(t, ok)
	return acceptedReply
}

func TestPipelining(t *testing.T) {
	// Issue many concurrent requests, having parameters of varying
	// sizes that may be fragmented. Buffers should not be shared
	// between them.
	client, server := net.Pipe()
	var wg sync.WaitGroup
	wg.Go(func() { newEchoServer(1<<20).HandleConnection(server, server) })
	const count = 500
	tag := func(i uint32) string {
		return string(bytes.Repeat([]byte{byte('a' + i%26)}, int(i*i%20000)))
	}
	wg.Go(func() {
		for i := uint32(0); i < count; i++ {
			client.Write(newCall(i, 1, writeCompound(tag(i), i), 1+int(i)*37))
		}
	})
	for range count {
		message, body := readReply(t, client)
		d := wire.NewDecoder(body)
		res := nfsv4.DecodeCompound4res(&d)
		require.NoError(t, d.Finish())
		require.Equal(t, nfsv4.Nfsstat4(message.Xid), res.Status)
		require.Equal(t, tag(message.Xid), string(res.Tag))
		require.Equal(t, 0, res.Resarray.Len())
	}
	client.Close()
	wg.Wait()
}

func TestGeneratedService(t *testing.T) {
	t.Run("Void", func(t *testing.T) {
		var w bytes.Buffer
		require.NoError(t, newEchoServer(0).HandleConnection(bytes.NewReader(newCall(5, 0, nil, 1<<20)), &w))
		message, body := readReply(t, &w)
		require.Equal(t, uint32(5), message.Xid)
		require.Empty(t, body)
	})

	t.Run("MaximumSize", func(t *testing.T) {
		call := newCall(1, 1, writeCompound("Hello", 0), 1<<20)
		// Tag (12 bytes), minor version, and array length.
		var w bytes.Buffer
		require.NoError(t, newEchoServer(20).HandleConnection(bytes.NewReader(call), &w))
		require.EqualError(
			t,
			newEchoServer(19).HandleConnection(bytes.NewReader(call), &w),
			"parameters exceed maximum size of 19 bytes",
		)
	})

	t.Run("Truncated", func(t *testing.T) {
		call := newCall(1, 1, writeCompound("Hello", 0), 1<<20)
		require.Equal(
			t,
			io.ErrUnexpectedEOF,
			newEchoServer(1000).HandleConnection(bytes.NewReader(call[:len(call)-4]), io.Discard),
		)
	})

	t.Run("UnknownProcedure", func(t *testing.T) {
		var w bytes.Buffer
		require.NoError(t, newEchoServer(100).HandleConnection(bytes.NewReader(newCall(1, 9, nil, 1<<20)), &w))
		message, _ := readReply(t, &w)
		require.Equal(t, rpcv2.PROC_UNAVAIL, getAcceptedReply(t, message).ReplyData.GetStat())
	})
}

type authenticatorFunc func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat)

func (f authenticatorFunc) Authenticate(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
	return f(ctx, credentials, verifier)
}

func newCallWithAuth(credentials, verifier rpcv2.OpaqueAuth) []byte {
	e := wire.NewEncoder(nil)
	message := rpcv2.NewRpcMsgWriter(e)
	message.SetXid(1)
	message.Body().CALL().WriteValue(rpcv2.CallBody{Rpcvers: 2, Prog: 1, Cred: credentials, Verf: verifier})
	return newRecord(e.Bytes(), e.Len())
}

func TestAuthenticatorBodies(t *testing.T) {
	// Clone the credentials, as servers reuse buffers. Reply
	// verifiers may refer to the request.
	var preserved [][]byte
	s := rpcserver.NewServer(map[uint32]rpcserver.Service{
		1: func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
			rpcv2.NewAcceptedReplyDataWriter(replyData).SUCCESS([0]byte{})
			return nil
		},
	}, authenticatorFunc(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
		preserved = append(preserved, bytes.Clone(credentials.Body))
		return ctx, *verifier, rpcv2.AUTH_OK
	}), 0)

	var expected [][]byte
	for i := range 10 {
		// Lengths of 391 to 400 bytes, which also covers padding.
		credentials := bytes.Repeat([]byte{byte(i + 1)}, 391+i)
		verifier := rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_SHORT, Body: bytes.Repeat([]byte{byte(i + 100)}, i+1)}
		expected = append(expected, credentials)
		var w bytes.Buffer
		require.NoError(t, s.HandleConnection(bytes.NewReader(newCallWithAuth(rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_SYS, Body: credentials}, verifier)), &w))
		message, _ := readReply(t, &w)
		require.Equal(t, verifier, getAcceptedReply(t, message).Verf)
	}
	require.Equal(t, expected, preserved)
}

func TestAuthenticatorFailure(t *testing.T) {
	// Requests that fail authentication should not be forwarded to
	// the service, and yield the status that was returned.
	s := rpcserver.NewServer(map[uint32]rpcserver.Service{
		1: func(ctx context.Context, vers, proc uint32, parameters []byte, replyData *wire.Encoder) error {
			t.Error("Service should not be called")
			return nil
		},
	}, authenticatorFunc(func(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat) {
		require.Equal(t, &rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_SHORT, Body: []byte{1, 2, 3}}, credentials)
		require.Equal(t, rpcv2.AUTH_NONE, verifier.Flavor)
		require.Empty(t, verifier.Body)
		return nil, rpcv2.OpaqueAuth{}, rpcv2.AUTH_REJECTEDCRED
	}), 0)
	var w bytes.Buffer
	require.NoError(t, s.HandleConnection(bytes.NewReader(newCallWithAuth(rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_SHORT, Body: []byte{1, 2, 3}}, rpcv2.OpaqueAuth{Flavor: rpcv2.AUTH_NONE})), &w))
	message, _ := readReply(t, &w)
	replyBody, ok := message.Body.AsREPLY()
	require.True(t, ok)
	rejectedReply, ok := replyBody.AsMSG_DENIED()
	require.True(t, ok)
	authStat, ok := rejectedReply.AsAUTH_ERROR()
	require.True(t, ok)
	require.Equal(t, rpcv2.AUTH_REJECTEDCRED, authStat)
}

func TestMalformedHeader(t *testing.T) {
	s := newEchoServer(1 << 20)
	valid := newCallWithAuth(rpcv2.OpaqueAuth{Body: []byte{1, 2, 3, 4, 5}}, rpcv2.OpaqueAuth{Body: []byte{1}})
	require.NoError(t, s.HandleConnection(bytes.NewReader(valid), io.Discard))

	for i := 1; i < len(valid); i++ {
		// Connection closed halfway through the header.
		require.Equal(t, io.ErrUnexpectedEOF, s.HandleConnection(bytes.NewReader(valid[:i]), io.Discard), i)
	}
	for i := 0; i < len(valid)-4; i++ {
		// Record that is too short to hold the header.
		record := bytes.Clone(valid[:4+i])
		binary.BigEndian.PutUint32(record, uint32(i)|0x80000000)
		require.EqualError(t, s.HandleConnection(bytes.NewReader(record), io.Discard), "attempted to read beyond end of record", i)
	}

	oversized := bytes.Clone(valid)
	binary.BigEndian.PutUint32(oversized[4+28:], 401)
	require.EqualError(t, s.HandleConnection(bytes.NewReader(oversized), io.Discard), "size of 401 bytes exceeds opaque_auth.body's maximum of 400 bytes")

	padding := bytes.Clone(valid)
	padding[4+32+5] = 1
	require.EqualError(t, s.HandleConnection(bytes.NewReader(padding), io.Discard), "padding contains non-zero values")
}

func TestReturnValueDiscardedUponFailure(t *testing.T) {
	// If a service writes part of a return value, but ends up
	// failing, only the failure should be reported.
	for name, tc := range map[string]struct {
		stat rpcv2.AcceptStat
		fail func(w rpcv2.AcceptedReplyDataWriter)
	}{
		"SystemError": {rpcv2.SYSTEM_ERR, func(w rpcv2.AcceptedReplyDataWriter) { w.Default(rpcv2.SYSTEM_ERR) }},
		"ProgramMismatch": {rpcv2.PROG_MISMATCH, func(w rpcv2.AcceptedReplyDataWriter) {
			w.PROG_MISMATCH(rpcv2.AcceptedReplyDataMismatchInfo{Low: 3, High: 4})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := rpcserver.NewServer(map[uint32]rpcserver.Service{
				1: func(ctx context.Context, vers, proc uint32, parameters []byte, e *wire.Encoder) error {
					w := rpcv2.NewAcceptedReplyDataWriter(e)
					w.SUCCESS([0]byte{})
					e.VariableLengthOpaque([]byte("Hello"))
					tc.fail(w)
					return nil
				},
			}, rpcserver.AllowAuthenticator, 0)
			var w bytes.Buffer
			require.NoError(t, s.HandleConnection(bytes.NewReader(newCallWithAuth(rpcv2.OpaqueAuth{}, rpcv2.OpaqueAuth{})), &w))
			message, body := readReply(t, &w)
			replyData := getAcceptedReply(t, message).ReplyData
			require.Equal(t, tc.stat, replyData.GetStat())
			if mismatchInfo, ok := replyData.AsPROG_MISMATCH(); ok {
				require.Equal(t, rpcv2.AcceptedReplyDataMismatchInfo{Low: 3, High: 4}, mismatchInfo)
			}
			require.Empty(t, body)
		})
	}
}
