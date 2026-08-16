# HTTP 接口

服务以 `/api` 为前缀提供 JSON 接口，覆盖吊杆、场次、挂载项目和载荷方案的登记与状态流转。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/battens` | 登记吊杆 |
| POST | `/api/shows` | 登记演出场次 |
| POST | `/api/items` | 登记挂载项目 |
| POST | `/api/plans` | 创建载荷方案草案 |
| POST | `/api/plans/{id}/submit` | 提交技术复核 |
| POST | `/api/plans/{id}/review` | 通过或驳回复核 |
| POST | `/api/plans/{id}/enable` | 启用已通过方案 |
| POST | `/api/plans/{id}/revoke` | 撤销启用方案 |
| POST | `/api/plans/{id}/new-version` | 从驳回方案创建新版本 |
| PUT | `/api/plans/{id}/items` | 修改草案挂载项 |
| GET | `/api/shows/{id}/unreviewed-plans` | 查询待复核方案 |

业务冲突返回 `409`，参数或状态不合法返回 `400`，响应体均为 JSON。
