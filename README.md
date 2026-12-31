# An XDR to Go compiler

For [Buildbarn Remote Execution](https://github.com/buildbarn/bb-remote-execution)
we have implemented a userspace [NFSv4](https://en.wikipedia.org/wiki/Network_File_System)
server. NFS makes use of [XDR (External Data Representation)](https://en.wikipedia.org/wiki/External_Data_Representation)
to describe its wire format. The XDR description for NFSv4 can be found
in [RFC 7531](https://datatracker.ietf.org/doc/html/rfc7531).

This repository provides a compiler that is capable of converting the
XDR description of NFSv4, and other protocols, to Go code. Unmarshaling
messages into trees of Go structs causes many small objects to be
allocated, which is costly for servers processing large numbers of
requests. The generated bindings therefore operate directly on buffers
holding encoded messages, while still being type safe.

Furthermore, the XDR to Go compiler is capable of emitting interfaces
for ONC RPCv2 ("Sun RPC") program definitions, as described in
[RFC 5531](https://datatracker.ietf.org/doc/html/rfc5531). A simple RPC
server implementation is also provided.

## Using the generated bindings

- `Decode*()` functions return structs whose opaques, strings, arrays
  and unions refer to the original buffer. **Such data must be cloned if
  it needs to outlive the buffer.** Messages are validated up front,
  meaning that accessing their contents cannot fail.
- Unions can be processed by calling `Visit()`, which calls into an
  interface having a method for every arm, or by calling the `As*()`
  method of a specific arm.
- `*Writer` types append values to a `wire.Encoder`. Fixed size fields
  can be set at any time through `Set*()`. Variable size fields must be
  written in order, where `After*()` provides access to the fields that
  follow. Writing another arm of a union replaces the previous one.
  Structures that don't contain any arrays, unions or optional data can
  also be written at once by calling `WriteValue()`.
- Array writers provide `Elements()` to access what has been written so
  far, and `AddAll()` to append elements of an existing array without
  decoding them. This can be used to cache and replay responses.
- Structures whose last field is an optional value of the same type are
  treated as linked lists. `*List` types can be used to iterate over
  their elements, which are of type `*Element`. Other optional data is
  accessed through `Get()`, and written by calling `Set()` or `Unset()`.
- `New*Service()` functions return services that can be provided to
  `rpcserver.NewServer()`. They return an error if the program did not
  write a complete return value.

```go
func (p *program) opRead(args nfsv4.Read4args, result nfsv4.Read4resWriter) {
	resok := result.NFS4_OK()
	n, eof, err := p.file.read(resok.DataBuffer(int(args.Count)), args.Offset)
	if err != nil {
		result.Default(nfsv4.NFS4ERR_IO)
		return
	}
	resok.SetEof(eof)
	resok.CommitData(n)
}
```

## Grammar accepted by the XDR to Go compiler

The grammar supported by the XDR to Go compiler should match with what's
described in RFCs 4506 and 5531, with the following differences:

- Every XDR description file should start with a `package` statement,
  containing the full name of the resulting Go package.
- After the `package` statement, there may be `import` statements. These
  can be used to express dependencies between XDR description files,
  similar to Protobuf schema files can also depend on each other.
- Fixed length arrays are only supported if their elements have a fixed
  size. Quadruple-precision floating point types are not supported, as
  Go lacks an equivalent type.
- As XDR's string type only permits ASCII characters, an `utf8string`
  type has been added for UTF-8.

Please refer to the `pkg/compiler/tests` and `pkg/protocols` directories
for examples.

## Bundled protocols

The `pkg/protocols` directory includes pregenerated copies of commonly
used XDR descriptions, such as ONC RPCv2 and NFSv4. Also included is a
copy of the NFS mount arguments protocol used by macOS.

## Why not use...

There are already a couple of other XDR libraries for Go. Examples
include:

- [github.com/davecgh/go-xdr](https://github.com/davecgh/go-xdr)
- [github.com/stellar/go/xdr](https://github.com/stellar/go/tree/master/xdr)
- [github.com/xdrpp/goxdr](https://github.com/xdrpp/goxdr)

All of these were considered, but turned out to be unsuitable for
Buildbarn's use case for one or more of the following reasons:

- They depend on runtime reflection,
- They don't include an XDR description compiler, requiring definitions
  to be translated to Go code manually,
- They don't support ONC RPCv2 `program` definitions,
- They can't compile XDR descriptions that depend on definitions coming
  from other protocols (e.g., NFSv4's dependency on ONC RPCv2).

## License

The XDR to Go compiler is Apache v2 licensed, just like other Buildbarn
components. **Protocols that are bundled under `pkg/protocols` are
subject to their original license terms.**
