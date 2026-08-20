# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。镜像构建后执行定向回归命令：

```bash
GOCACHE=/private/tmp/go-cc-00031-cache go test ./internal/httpapi -run '^TestSurveyQualityUsesGetRoute$' -count=1
```

## 环境构建与编译

当前平台为 linux/arm64。执行 `docker build -f benzhi.Dockerfile -t go-ecology-observation-hub__011-bug:20260819 .` 后镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤

创建一场采样会话后，对 `/surveys/{id}/quality` 发起 GET 请求，并执行上述定向测试。

## 实际错误输出

```text
--- FAIL: TestSurveyQualityUsesGetRoute (0.00s)
    quality_route_test.go:22: GET survey quality must succeed, status=405 body=Method Not Allowed
FAIL
FAIL    example.com/ecology-observation-hub/internal/httpapi
FAIL
```

## 期望行为

质量摘要是只读查询，应由 GET 路由返回 200；提交读数和完成会话仍使用 POST。
