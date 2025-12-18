# Lab4 Go 转换进度

## 完成状态

**测试转换**: 17/17 (100%)
**编译状态**: ✅ 通过
**总代码量**: 20个文件, 3032行

## 已完成文件

### 核心实现 (3个)
```
connection/tcp_state.go       202行  - TCP状态管理
connection/tcp_connection.go  230行  - TCP连接实现
connection/harness.go          515行  - 测试框架（已扩展）
```

### 测试文件 (17个, 2085行)
```
基础连接 (6):
  fsm_connect_test.go           - 3个测试场景
  fsm_connect_relaxed_test.go   - 3个测试场景
  fsm_listen_test.go            - 1个测试场景
  fsm_listen_relaxed_test.go    - 1个测试场景
  fsm_loopback_test.go          - 循环回送测试
  fsm_loopback_win_test.go      - 乱序循环测试

关闭流程 (2):
  fsm_active_close_test.go      - 6个测试场景
  fsm_passive_close_test.go     - 4个测试场景

ACK/RST (4):
  fsm_ack_rst_test.go           - 5个测试场景
  fsm_ack_rst_relaxed_test.go   - 3个测试场景
  fsm_ack_rst_win_test.go       - 3个测试场景
  fsm_ack_rst_win_relaxed_test.go - 3个测试场景

重传 (4):
  fsm_retx_test.go              - 1个测试场景（含辅助函数）
  fsm_retx_relaxed_test.go      - 1个测试场景
  fsm_retx_win_test.go          - 3个测试场景
  fsm_reorder.cc                - 段重排序测试

窗口 (1):
  fsm_winsize_test.go           - 2个测试场景
```

### Reassembler 测试 (8个)
**已在 Lab1 完成**（`sponge-go/reassembler/` 目录）:
- stream_reassembler_single_test.go
- stream_reassembler_seq_test.go
- stream_reassembler_dup_test.go
- stream_reassembler_holes_test.go
- stream_reassembler_many_test.go
- stream_reassembler_overlapping_test.go
- stream_reassembler_win_test.go
- stream_reassembler_cap_test.go

## 测试框架 API

```go
// 创建
h := NewTCPTestHarness(t, cfg)
h := InEstablished(t, cfg, txISN, rxISN)  // 预配置场景

// 动作
h.Connect()
h.Write(data, nil)
h.Close()
h.Tick(ms)

// 发送段
h.SendSYN(seqno, &ackno)
h.SendACK(seqno, ackno, nil)
h.SendFIN(seqno, &ackno)
h.SendRST(seqno, &ackno)
h.SendData(seqno, ackno, data)

// 验证
h.ExpectState(ESTABLISHED)
h.ExpectOneSegment(CombineCheckers(WithSYN(true), WithACK(false)))
h.ExpectNoSegment()
h.ExpectBytesInFlight(n)
h.ExpectUnassembledBytes(n)
h.ExpectLingerTimer(ms)

// 检查器
WithSYN(bool), WithACK(bool), WithFIN(bool), WithRST(bool)
WithSeqno(n), WithAckno(n), WithPayloadSize(n), WithNoFlags()
CombineCheckers(...)

// 预配置场景
InListen, InSynSent, InEstablished, InFinWait1, InFinWait2
InCloseWait, InLastAck, InClosing, InTimeWait
```

## 使用示例

```go
func TestFSMXxx(t *testing.T) {
    cfg := *tcp.NewTCPConfig()

    t.Run("test-name", func(t *testing.T) {
        h := NewTCPTestHarness(t, cfg)
        h.Connect()
        h.Tick(1)

        seg := h.ExpectOneSegment(CombineCheckers(
            WithSYN(true),
            WithACK(false),
        ))

        h.ExpectState(SYN_SENT)

        isn := wrapping.NewWrappingInt32(12345)
        h.SendSYN(isn, nil)
        h.Tick(1)

        h.ExpectState(SYN_RCVD)
    })
}
```

## 运行测试

```bash
cd /root/me/CS144-Sponge/sponge-go
go test ./connection/fsm_xxx_test.go -v
```
