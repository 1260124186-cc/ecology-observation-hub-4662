# 修复前故障复现（Docker）

## 项目与标准命令

项目使用 Go 1.26.2。执行 `docker build -f benzhi.Dockerfile -t go-ecology-observation-hub__017-bug:20260819 .` 构建镜像，并在容器内执行 `go build ./...` 和定向测试命令。

## 环境构建与编译

当前 arm64 平台的镜像构建成功，容器内 `go build ./...` 成功。

## 故障触发步骤

在容器内执行：

```text
go test ./internal/service -run '^TestSurveyCannotCompleteWhenCapturedReadingNeedsReview$' -count=1
```

## 实际错误输出

```text
--- FAIL: TestSurveyCannotCompleteWhenCapturedReadingNeedsReview (0.00s)
    review_completion_test.go:25: expected a survey with a review-required reading to remain incomplete
FAIL
```

## 期望行为

含待人工复核读数的采样会话不能被完成。
