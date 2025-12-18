# ByteStream - Lab 0

A reliable, in-order byte stream with bounded capacity.

## Files Mapping

| Go File | C++ Original |
|---------|-------------|
| `byte_stream.go` | `libsponge/byte_stream.{hh,cc}` |
| `harness.go` | `tests/byte_stream_test_harness.{hh,cc}` |
| `byte_stream_construction_test.go` | `tests/byte_stream_construction.cc` |
| `byte_stream_one_write_test.go` | `tests/byte_stream_one_write.cc` |
| `byte_stream_two_writes_test.go` | `tests/byte_stream_two_writes.cc` |
| `byte_stream_capacity_test.go` | `tests/byte_stream_capacity.cc` |
| `byte_stream_many_writes_test.go` | `tests/byte_stream_many_writes.cc` |

## Interface Contract

Implement all methods in `byte_stream.go`:

```go
func NewByteStream(capacity int) *ByteStream
func (bs *ByteStream) Write(data []byte) (int, error)  // io.Writer
func (bs *ByteStream) Read(p []byte) (int, error)      // io.Reader
func (bs *ByteStream) Peek(n int) ([]byte, error)
func (bs *ByteStream) Pop(n int) error
func (bs *ByteStream) EndInput()
func (bs *ByteStream) InputEnded() bool
func (bs *ByteStream) BufferEmpty() bool
func (bs *ByteStream) Eof() bool
func (bs *ByteStream) BufferSize() int
func (bs *ByteStream) RemainingCapacity() int
func (bs *ByteStream) BytesWritten() uint64
func (bs *ByteStream) BytesRead() uint64
func (bs *ByteStream) SetError(err error)
func (bs *ByteStream) Error() error
```

**Standard Interfaces:**
- `Write()` implements `io.Writer` interface
- `Read()` implements `io.Reader` interface
- These allow ByteStream to integrate with Go's standard library

## Key Semantics

- **Bounded capacity**: Fixed size, reject writes when full
- **Partial writes**: `Write` may accept fewer bytes than requested
- **Half-close**: Can `EndInput()` while reader continues draining buffer
- **EOF**: `Eof()` returns true only when `InputEnded() && BufferEmpty()`
- **Error state**: `SetError()` marks stream as errored, `Error()` retrieves the error

## Go-Specific Features

### Standard Library Integration
ByteStream implements `io.Reader` and `io.Writer` for seamless integration with Go's I/O ecosystem:
```go
var bs ByteStream
io.Copy(destination, &bs)  // Read from ByteStream
io.Copy(&bs, source)       // Write to ByteStream
```

### Error Handling
Methods that can fail return errors following Go conventions:
```go
n, err := bs.Write(data)
if err != nil {
    log.Fatal(err)
}
```

The stream also maintains an internal error state (like C++ `_error` flag):
```go
bs.SetError(errors.New("stream corrupted"))
if err := bs.Error(); err != nil {
    // Handle stream error
}
```

## Run Tests

```bash
cd /root/me/CS144-Sponge/sponge-go
go test -v ./bytestream
```
