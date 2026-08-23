# EmergencyCast 评测构建说明

EmergencyCast 为应急广播内容路由演练服务：配置区域/终端/模板，提交演练消息后按语言、覆盖范围、优先级与终端限制生成可解释投递计划，路由快照在发起时冻结，支持回执写入、幂等重试、封存与复盘。

## 环境

- Go 1.26.3（`GOTOOLCHAIN=local`，不下载切换版本）
- SQLite 3.46.1（`modernc.org/sqlite` v1.52.0 纯 Go 驱动，离线可构建）
- 构建：`CGO_ENABLED=0`

## 命令

```bash
go build ./...
go vet   ./...
go test  ./...
go run ./cmd/emergencycast -db ./emergencycast.db     # 启动服务，默认 :8080
go run ./cmd/emergencycast --smoke-test               # 离线自检，退出码 0
```

## API

- `GET /api/healthz`、`GET /api/self-check`：本地安全检查
- `GET /api/regions`、`POST /api/regions`、`GET /api/regions/{id}/descendants`
- `GET /api/terminals`、`POST /api/terminals`、`PUT /api/terminals/{id}`
- `GET /api/templates`、`POST /api/templates`、`POST /api/templates/{id}/activate`
- `POST /api/drills`、`POST /api/drills/{id}/validate`、`POST /api/drills/{id}/launch`、`GET /api/drills/{id}/plan`、`POST /api/drills/{id}/complete`、`POST /api/drills/{id}/seal`
- `POST /api/drills/{id}/receipts`（幂等）、`GET /api/drills/{id}/receipts`
- `POST /api/drills/{id}/review`、`GET /api/drills/{id}/review`

## Docker 双架构

```bash
# linux/amd64
bash build_benzhi_docker.sh my-emergencycast linux/amd64
docker run --rm my-emergencycast:latest --smoke-test

# linux/arm64
bash build_benzhi_docker.sh my-emergencycast-arm linux/arm64
docker run --rm my-emergencycast-arm:latest --smoke-test
```

镜像默认 `CMD ["--smoke-test"]`：容器启动即执行确定性端到端演练（创建区域/终端/模板 → 发起演练冻结计划 → 写回执验证幂等 → 封存 → 关闭重开验证持久化恢复），输出 `emergencycast smoke test passed` 后以 0 退出。
