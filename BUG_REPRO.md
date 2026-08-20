# 项目与标准命令
本题验证协议洞察只统计已完成采样。

# 环境构建与编译
```bash
go test ./internal/service -run '^TestInsightsExcludeObservationsFromCollectingSurveys$' -count=1
```

# 故障触发步骤
1. 启动森林协议采样会话。
2. 只录入一个指标，不完成会话。
3. 读取协议洞察，观察未完成读数被计入样本总数。

# 实际错误输出
```text
expected collecting survey samples excluded, got 1
```

# 期望行为
采集中会话的读数不应进入当前协议洞察。
