# ecology-observation-hub__017 Docker 交付说明

## 项目概览
- Ecology Observation Hub is a small Go HTTP service for research teams that coordinate observation protocols, field sites, survey sessions, and measured values. It uses an in-memory
- Go module: `example.com/ecology-observation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh ecology-observation-hub__017-benzhi linux/amd64
docker run --rm -it ecology-observation-hub__017-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18091`
