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
