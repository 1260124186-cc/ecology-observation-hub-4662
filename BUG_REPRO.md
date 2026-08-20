# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。镜像构建后执行定向回归命令：

```bash
GOCACHE=/private/tmp/go-cc-00031-cache go test ./internal/httpapi -run '^TestProtocolEventsUsesGetRoute$' -count=1
```

## 环境构建与编译

当前平台为 linux/arm64。执行 `docker build -f benzhi.Dockerfile -t go-ecology-observation-hub__015-bug:20260819 .` 后镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤

创建一个采样协议后，向 `/protocol-events?protocol_id=<协议ID>` 发起 GET 请求，并执行上述定向测试。

## 实际错误输出

```text
--- FAIL: TestProtocolEventsUsesGetRoute (0.00s)
    protocol_events_route_test.go:22: GET protocol events must succeed, status=405 body=Method Not Allowed
FAIL
FAIL    example.com/ecology-observation-hub/internal/httpapi
FAIL
```

## 期望行为

协议事件统计是只读查询，应由 GET 路由返回 200 和对应的事件统计。
