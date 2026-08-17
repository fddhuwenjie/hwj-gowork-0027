# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0027`
- 项目名称：轨道几何测量复核服务
- 项目说明：管理线路区段、测量任务、里程点读数、复核批次和超限处置的 Go 服务

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0027:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0027:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0027:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 轨道几何测量复核服务

本服务提供轨道几何测量数据的录入、复核、超限处置及区段风险摘要查询能力，采用标准库 HTTP JSON API 和线程安全内存存储。

## 项目结构

```
.
├── cmd/track-service/main.go      # 服务启动入口
├── internal/model/                # 领域模型
├── internal/store/                # 数据存储接口及内存实现
├── internal/service/              # 业务服务层
├── internal/httpapi/              # HTTP JSON API 处理器与路由
├── docs/api.md                    # 接口文档
├── examples/curl.md               # curl 调用示例
└── go.mod
```

固定环境文件（Dockerfile、benzhi.Dockerfile、.dockerignore、build_docker.sh、build_benzhi_docker.sh）已存在于仓库根目录，用于容器构建，此处不再重复生成。

## 核心业务

- 线路区段、测量任务、里程点读数、复核批次、处置单。
- 同一任务读数里程必须严格递增且不得越出区段范围。
- 任务提交后读数不可改动，复核结论基于同一版本数据。
- 超限处置关闭后，新测量仍可重新触发风险。
- 区段风险摘要按当前未关闭处置的最高等级和最近测量时间计算。

## 运行

```bash
go run ./cmd/track-service
```

服务默认监听 `:8080`。

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 环境要求

- Go 1.21（go.mod 指定）
- 实际构建可使用 go1.26.5，GOTOOLCHAIN=local
