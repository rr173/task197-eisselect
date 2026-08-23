# task197-eisselect：电池电化学阻抗等效模型选择服务

电池研发工程师上传电芯在温度和 SOC 条件下的复阻抗谱点，登记候选等效电路
拓扑，服务执行带参数边界的复数最小二乘拟合并检测残差趋势。工程师可锁定
异常频段、屏蔽后重跑候选模型，最后发布版本化的模型选择结论。

## 标准命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 端到端自检（不启动长驻服务，验证完整业务闭环与数据库重启恢复）
go run ./cmd/eisselect --smoke-test

# 启动服务
go run ./cmd/eisselect --addr :8080 --db ./task197-eisselect.db
```

## API 入口（统一前缀 /api）

| 能力 | 入口 |
| --- | --- |
| 数据集创建/列表/详情/谱点/归档/哈希 | `POST /api/datasets`、`GET /api/datasets`、`GET /api/datasets/{id}`、`GET /api/datasets/{id}/points`、`POST /api/datasets/{id}/archive`、`GET /api/datasets/{id}/hash` |
| 拓扑登记/查询/更新/停用/恢复/阻抗预览 | `POST /api/topologies`、`GET /api/topologies`、`GET /api/topologies/{id}`、`GET /api/topologies/{id}/elements`、`PUT /api/topologies/{id}`、`POST /api/topologies/{id}/disable`、`POST /api/topologies/{id}/recover`、`GET /api/topologies/{id}/impedance` |
| 拟合任务创建/列表/详情/执行/取消/迭代 | `POST /api/fits`、`GET /api/fits`、`GET /api/fits/{id}`、`POST /api/fits/{id}/run`、`POST /api/fits/{id}/cancel`、`GET /api/fits/{id}/iterations` |
| 残差诊断 | `POST /api/fits/{id}/residual`、`GET /api/fits/{id}/residuals`、`GET /api/residuals/{id}` |
| 频段屏蔽 | `POST /api/masks`、`GET /api/datasets/{id}/masks`、`GET /api/datasets/{id}/masks/impact`、`DELETE /api/masks/{id}` |
| 结论发布 | `POST /api/conclusions`、`GET /api/conclusions`、`GET /api/conclusions/{id}`、`POST /api/conclusions/{id}/publish` |
| 元信息 | `GET /api/stats`、`GET /api/version`、`GET /api/health` |

## 快速示例

```bash
# 1. 创建数据集（带 3 个谱点）
curl -s -X POST localhost:8080/api/datasets -d '{
  "name":"电芯B","temperature_c":25,"soc_pct":80,
  "points":[{"frequency_hz":0.1,"real_ohm":100,"imag_ohm":-50},
            {"frequency_hz":1.0,"real_ohm":120,"imag_ohm":-80},
            {"frequency_hz":10.0,"real_ohm":200,"imag_ohm":-40}]
}'

# 2. 登记拓扑
curl -s -X POST localhost:8080/api/topologies -d '{
  "name":"R-RC","description":"单时间常数模型",
  "elements":[{"kind":"R","params":[{"name":"R","initial":50,"lo":1,"hi":500,"fixed":false}]},
              {"kind":"R","params":[{"name":"R","initial":200,"lo":10,"hi":2000,"fixed":false}]},
              {"kind":"C","params":[{"name":"C","initial":0.0001,"lo":0.000001,"hi":0.1,"fixed":false}]}]
}'

# 3. 创建并执行拟合任务
curl -s -X POST localhost:8080/api/fits -d '{"dataset_id":1,"topology_id":1}'
curl -s -X POST localhost:8080/api/fits/1/run

# 4. 残差诊断、屏蔽异常频段、发布结论（按需调用）
```

## 持久化

SQLite（modernc.org/sqlite，纯 Go 驱动，CGO 无关）。表：`datasets`、
`spectrum_points`、`topologies`、`circuit_elements`、`fit_tasks`、
`fit_iterations`、`band_masks`、`residual_analyses`、`conclusions`。
重启后从最后一次迭代快照续传未完成任务；数据集哈希保证重复上传不重复拟合。
