# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 服务提供森林观测协议、站点和洞察。当前平台为 linux/arm64，镜像构建命令为 `docker build -f benzhi.Dockerfile -t go-ecology-observation-hub__006-bug:20260819 .`。

## 环境构建与编译

镜像在当前平台构建成功。容器内执行 `go version` 输出 `go version go1.26.2 linux/arm64`，执行 `go build ./...` 成功。

## 故障触发步骤

在容器工作目录中执行：

```bash
go test ./internal/service -run '^TestInsightsExcludeSamplesFromPausedSites$' -count=1
```

## 实际错误输出

```text
--- FAIL: TestInsightsExcludeSamplesFromPausedSites (0.00s)
    surveys_test.go:110: paused-site samples inflated current insights: got 4, want 2
FAIL
FAIL	example.com/ecology-observation-hub/internal/service	0.001s
FAIL
```

## 期望行为

暂停站点以前采集的读数不再计入当前协议洞察，仍可用站点的两条读数继续保留在样本总数和趋势中。
