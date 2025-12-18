# Sponge-Go

Go implementation of Stanford CS144 Sponge
- 采用 Go 标准库/最佳实践, 其次是参考已有 C++ 代码.

C++ 代码转换原则:
- 命名: C++ snake_case → Go CamelCase（导出）
- 接口: 与 C++ 版本的接口语义保持一致
- 目录: Go 标准布局(实现+测试同包)
- 类型映射: size_t→int, const string&→[]byte
- 测试: 测试用例与 C++ 版本一一对应
- 错误处理: 返回 error 而非 bool 标志
- 标准库: ByteStream 实现 io.Reader/io.Writer 接口
- 注释: Go 注释风格,内容不变

## Go-Specific Improvements

### 1. Standard Interface Implementation
- **io.Reader/io.Writer**: ByteStream 实现了 Go 标准接口，可直接用于 `io.Copy()` 等标准库函数
- **Error Handling**: 所有可能失败的操作返回 `error`，符合 Go 惯例

### 2. Error State Management
- 添加了 `SetError(err error)` 和 `Error() error` 方法
- 对应 C++ 的 `set_error()` 和 `error()` 方法，但使用 Go 的 error 类型

### 3. Enhanced Testing
- 使用 Go 标准 `testing` 包
- 支持环境变量 `SEED` 控制随机测试的种子（用于复现）
  ```bash
  SEED=12345 go test -v ./bytestream
  ```

## Structure

```
sponge-go/
├── bytestream/             # Lab 0: Reliable byte stream
├── reassembler/            # Lab 1: Stream reassembler
├── wrapping/               # Lab 2: Sequence number wrapping
├── tcp/                    # Lab 2: TCP helper structures
├── receiver/               # Lab 2: TCP receiver
├── sender/                 # Lab 3: TCP sender (future)
├── connection/             # Lab 4: TCP connection (future)
└── cmd/webget/             # HTTP GET utility
```

## C++ Mapping

| Go Package | C++ Original |
|-----------|-------------|
| `bytestream/` | `libsponge/byte_stream.*` + `tests/byte_stream_*` |
| `reassembler/` | `libsponge/stream_reassembler.*` + `tests/fsm_stream_reassembler_*` |
| `wrapping/` | `libsponge/wrapping_integers.*` + `tests/wrapping_integers_*` |
| `tcp/` | `libsponge/tcp_helpers/*` |
| `receiver/` | `libsponge/tcp_receiver.*` + `tests/recv_*` |
| `cmd/webget/` | `apps/webget.cc` |

## Lab 0: ByteStream (Completed)

Implemented `bytestream/byte_stream.go` - a reliable, in-order byte stream with bounded capacity.

```bash
cd /root/me/CS144-Sponge/sponge-go
go test -v ./bytestream
```

## Lab 1: Stream Reassembler (Completed)

Implemented `reassembler/stream_reassembler.go` - assembles out-of-order byte stream segments.

Run tests:
```bash
cd /root/me/CS144-Sponge/sponge-go
go test -v ./reassembler
```

## Lab 2: TCP Receiver (Completed)

实现 TCP 接收器和序列号包装：
- `wrapping/wrapping_integers.go` - Wrap/Unwrap 函数
- `receiver/tcp_receiver.go` - SegmentReceived/Ackno/WindowSize 方法

测试：
```bash
go test ./wrapping ./receiver -v
```

17 个文件已转换，编译通过。

## Lab 3: TCP Sender (Completed)

实现 TCP 发送器：
- `sender/tcp_sender.go` - FillWindow/AckReceived/Tick 方法
- 发送 SYN/数据/FIN 段，窗口管理，重传定时器

测试：
```bash
go test ./sender -v
```

## Lab 4: TCP Connection (Partial Implementation)

实现 TCP 连接：
- `connection/tcp_connection.go` - **部分实现，基础功能可用**

### 已实现的功能：
1. **连接建立** - Connect/passive open ✅
2. **数据传输** - Write/Read基础功能 ✅
3. **连接关闭** - EndInputStream基础支持 ✅
4. **RST处理** - 接收RST并设置错误状态 ✅
5. **定时器管理** - Tick和linger机制 ✅

### 关键修复：
- 修复了 sender.SegmentsOut() 不清空队列导致重复发送的bug
- 实现了被动连接建立（LISTEN->SYN_RECV）
- 实现了被动关闭检测和TIME_WAIT机制

### 当前测试状态：
```bash
go test ./connection -v
```
- 部分测试通过（3/17个测试套件）
- 主要失败原因：边缘情况和特定协议行为未完全实现

### 需要进一步完善的部分：
1. RST段的完整验证逻辑（LISTEN/SYN_SENT state）
2. 某些写入场景的窗口管理
3. 特定重传和重排序场景

测试：
```bash
go test ./connection -v
```
