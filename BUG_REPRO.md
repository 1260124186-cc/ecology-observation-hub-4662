# 修复前故障复现（Docker）

## 项目与标准命令

项目为生态观测任务协调服务，标准构建命令为 `go build ./...`，服务入口为 `go run ./cmd/server`。

## 环境构建与编译

当前 arm64 平台可使用项目随附的 Docker 构建脚本构建镜像；容器内执行 `go build ./...` 可通过。

## 故障触发步骤

启动一个森林采样会话但不提交完成请求，然后查看协议概览。

## 实际错误输出

概览中的 completed_surveys 增加，而 collecting_surveys 没有反映该会话。

## 期望行为

未完成的采样会话只能计入 collecting_surveys，不能作为完成结果展示。
