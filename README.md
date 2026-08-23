# EmergencyCast 应急广播内容路由演练服务

应急通信人员配置区域、接收终端能力和广播模板后，提交演练消息，系统按语言、覆盖范围、优先级和终端限制生成可解释的投递计划。消息经历草拟、校验、演练中、完成、封存；一次演练的路由快照在发起时冻结，终端配置后续变化不改写历史。

## 业务域

- 区域（Region）：树形覆盖结构，父区域聚合子区域终端。
- 终端（Terminal）：接收终端，声明语言能力、设备类型与电量限制。
- 模板（Template）：预审广播模板，含语言、优先级与内容，版本化快照。
- 演练消息（DrillMessage）：草拟 → 校验 → 演练中 → 完成 → 封存。
- 路由决策（RouteDecision）：冻结的投递计划，每个终端一条可解释决策。
- 回执（Receipt）：终端的 ack/nack/timeout，按 (演练, 终端) 幂等去重。
- 复盘（Review）：按冻结计划与回执聚合的演练复盘。

## 标准命令

```bash
# 环境（固定工具链，不下载/切换 Go 版本）
export GOTOOLCHAIN=local
export CGO_ENABLED=0

go build ./...
go vet   ./...
go test  ./...

# 启动服务（默认 :8080）
go run ./cmd/emergencycast -db emergencycast.db

# 离线自检（创建临时库、跑完整演练、关闭重开验证持久化后退出 0）
go run ./cmd/emergencycast --smoke-test
```

## API 入口

所有路由以 `/api` 开头，JSON 进出：

- 区域：`POST /api/regions`、`GET /api/regions`、`GET /api/regions/{id}`、`GET /api/regions/{id}/descendants`
- 终端：`POST /api/terminals`、`GET /api/terminals`、`GET /api/terminals/{id}`、`PUT /api/terminals/{id}`
- 模板：`POST /api/templates`、`GET /api/templates`、`GET /api/templates/{id}`、`POST /api/templates/{id}/activate`、`POST /api/templates/{id}/retire`
- 演练：`POST /api/drills`、`GET /api/drills`、`GET /api/drills/{id}`、`POST /api/drills/{id}/validate`、`POST /api/drills/{id}/launch`、`POST /api/drills/{id}/complete`、`GET /api/drills/{id}/plan`、`POST /api/drills/{id}/seal`
- 回执：`POST /api/drills/{id}/receipts`、`GET /api/drills/{id}/receipts`
- 复盘：`POST /api/drills/{id}/review`、`GET /api/drills/{id}/review`、`GET /api/reviews`
- 系统：`GET /api/healthz`、`GET /api/self-check`

## 持久化

SQLite（`modernc.org/sqlite`，纯 Go 驱动，无 CGO）保存区域、终端、模板、演练、路由决策、回执与复盘。服务重启后从最后持久化的快照恢复；已封存演练只读，后到回执被拒绝。

## 关键不变量

- 发起演练时路由快照冻结（原子事务写入决策 + 快照 + 状态）。
- 同一演练对同一终端幂等重试不会重复计数。
- 已封存演练拒绝一切后续写入。
- 终端配置后续变化不影响已冻结历史。
