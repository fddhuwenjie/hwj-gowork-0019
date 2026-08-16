# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0019`
- 项目名称：舞台吊杆载荷复核服务
- 项目说明：舞台吊杆载荷复核服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0019:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0019:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0019:benzhi-amd64 bash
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

# 舞台吊杆载荷复核服务

本服务用于剧场舞台吊杆的载荷复核管理，支持吊杆登记、演出场次登记、挂载项目录入、载荷方案提交、技术复核、方案启用与撤销，并能够查询每个场次尚未复核的方案。

## 功能特性

- 吊杆登记：记录吊杆的额定载荷。
- 演出场次登记：创建演出场次。
- 挂载项目录入：登记具有重量的设备或物品。
- 载荷方案提交：为某场次的吊杆选择挂载项目，自动校验总重量不超过额定载荷。
- 技术复核：对已提交的方案进行通过或驳回。
- 方案启用：将通过复核的方案设为启用状态，同一场次内同一吊杆仅允许一个启用方案。
- 方案撤销：撤销启用方案，立即释放吊杆占用。
- 查询未复核方案：获取指定场次所有状态为“已提交待复核”的方案。

## 技术栈

- Go 1.21（兼容 go1.26.5，GOTOOLCHAIN=local）
- 标准库 `net/http` 提供 JSON HTTP API
- 内存存储实现，无外部依赖

## 项目结构

```
.
├── cmd/
│   └── server/          # 服务入口
│       └── main.go
├── internal/
│   ├── domain/          # 领域模型
│   │   └── model.go
│   ├── storage/         # 内存存储
│   │   └── memory.go
│   ├── service/         # 业务逻辑
│   │   ├── service.go
│   │   ├── errors.go
│   │   └── service_test.go
│   └── httpapi/         # HTTP 接口
│       ├── handlers.go
│       └── handlers_test.go
├── go.mod
└── README.md
```

## 快速开始

### 本地运行

```bash
go run ./cmd/server
```

服务默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go vet ./...
go build ./...
go test -race ./...
```

## API 文档

所有接口均使用 JSON 格式请求与响应。

### 1. 登记吊杆

`POST /api/battens`

请求体：
```json
{
  "id": "batten-1",
  "name": "主吊杆",
  "rated_load_kg": 500
}
```

响应：`201 Created`，返回吊杆信息。

### 2. 登记演出场次

`POST /api/shows`

请求体：
```json
{
  "id": "show-1",
  "name": "《天鹅湖》"
}
```

响应：`201 Created`，返回场次信息。

### 3. 录入挂载项目

`POST /api/items`

请求体：
```json
{
  "id": "item-1",
  "name": "LED 灯",
  "weight_kg": 50
}
```

响应：`201 Created`，返回挂载项目信息。

### 4. 创建载荷方案（草案）

`POST /api/plans`

请求体：
```json
{
  "show_id": "show-1",
  "batten_id": "batten-1",
  "item_ids": ["item-1", "item-2"]
}
```

响应：`201 Created`，返回方案信息，状态为 `draft`。

若挂载项目总重量超过吊杆额定载荷，返回 `400 Bad Request`。

### 5. 提交复核

`POST /api/plans/{plan_id}/submit`

将方案状态从 `draft` 变为 `submitted`。

### 6. 技术复核

`POST /api/plans/{plan_id}/review`

请求体：
```json
{
  "approved": true,
  "comment": "通过"
}
```

- `approved: true`：状态变为 `approved`；
- `approved: false`：状态变为 `rejected`。

### 7. 启用方案

`POST /api/plans/{plan_id}/enable`

要求方案状态为 `approved`，且同一场次同一吊杆没有其他启用方案。成功后状态变为 `enabled`。

### 8. 撤销启用

`POST /api/plans/{plan_id}/revoke`

要求方案状态为 `enabled`，成功后状态变为 `revoked`，释放吊杆。

### 9. 创建新版本（仅驳回方案可用）

`POST /api/plans/{plan_id}/new-version`

要求方案状态为 `rejected`，创建新方案（新 ID），版本号加 1，状态为 `draft`，挂载项与父方案相同，可后续修改。

### 10. 修改方案挂载项（仅草案）

`PUT /api/plans/{plan_id}/items`

请求体：
```json
{
  "item_ids": ["item-1"]
}
```

仅允许 `draft` 状态方案修改挂载项，并重新校验载荷。

### 11. 查询未复核方案

`GET /api/shows/{show_id}/unreviewed-plans`

返回该场次所有状态为 `submitted` 的方案列表。

## 部署与容器化

本仓库已包含 Docker 相关文件（`Dockerfile`、`benzhi.Dockerfile`、`.dockerignore`、`build_docker.sh`、`build_benzhi_docker.sh`），可分别构建 `linux/amd64` 和 `linux/arm64` 架构镜像，并在无网络环境下离线运行。

构建命令：
```bash
./build_docker.sh
./build_benzhi_docker.sh
```

## 许可证

本项目仅用于演示与教学目的。
