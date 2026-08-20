# 项目与标准命令
本题验证协议事件统计的 protocol_id 隔离。

# 环境构建与编译
```bash
go test ./internal/service -run '^TestProtocolEventCountsOnlyIncludeRequestedProtocol$' -count=1
```

# 故障触发步骤
1. 创建两个协议并分别产生事件。
2. 只查询其中一个 protocol_id。
3. 观察返回统计仍包含未请求协议的事件。

# 实际错误输出
```text
protocol event counts include events outside requested protocol
```

# 期望行为
协议事件统计应只返回请求协议对应的事件。
