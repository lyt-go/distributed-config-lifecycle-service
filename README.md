# 配置中心（config-center）

一个基于纯 Go 标准库的**配置中心后端服务**，采用标准分层架构（`cmd` / `internal` / `pkg`），零第三方依赖，开箱即跑。提供应用、环境、配置项、配置版本、发布记录、订阅等完整管理能力，并内置版本发布与发布状态机。

## 运行

```bash
cd origin
go run ./cmd/server
# 或指定端口
PORT=8080 go run ./cmd/server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | 空 | 完整监听地址（优先于 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大每页条数 |
| `LOG_LEVEL` | `info` | 日志级别：debug/info/warn/error |

## 业务模型

| 实体 | 说明 | 状态机 / 关键逻辑 |
|------|------|------------------|
| Application（应用） | 接入配置中心的服务 | 唯一编码校验 |
| Environment（环境） | dev/test/prod，隶属应用 | 应用+环境唯一 |
| ConfigItem（配置项） | string/number/bool/json 四类 | 应用+环境+键唯一 |
| ConfigVersion（配置版本） | 一次变更的配置快照 | `draft -> published -> archived` |
| PublishRecord（发布记录） | 版本发布留痕 | `pending -> publishing -> published -> rolledback` |
| Subscription（订阅） | webhook/email 变更订阅 | 应用外键校验 |

## 发布流程

1. 创建配置版本（草稿）→ `POST /api/versions`
2. 发布版本：快照当前活跃配置、生成 pending 发布记录 → `POST /api/versions/{id}/publish`
3. 驱动发布记录：`start`（pending→publishing）→ `finish`（publishing→published）→ 可选 `rollback`（published→rolledback）

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误映射 `400/404/409/500`。

### 应用

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/applications` | 新增应用 |
| GET | `/api/applications` | 分页列表（`status`/`keyword`） |
| GET | `/api/applications/{id}` | 查询应用 |
| PUT | `/api/applications/{id}` | 更新应用 |
| DELETE | `/api/applications/{id}` | 删除应用 |

### 环境

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/environments` | 新增环境 |
| GET | `/api/environments` | 分页列表（`app_id`/`status`） |
| GET | `/api/environments/{id}` | 查询环境 |
| PUT | `/api/environments/{id}` | 更新环境 |
| DELETE | `/api/environments/{id}` | 删除环境 |

### 配置项

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/configs` | 新增配置项 |
| GET | `/api/configs` | 分页列表（`app_id`/`env_id`/`type`/`status`/`keyword`） |
| GET | `/api/configs/{id}` | 查询配置项 |
| PUT | `/api/configs/{id}` | 更新配置项 |
| DELETE | `/api/configs/{id}` | 删除配置项 |

### 配置版本

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/versions` | 新增版本（草稿） |
| GET | `/api/versions` | 分页列表（`app_id`/`env_id`/`status`） |
| GET | `/api/versions/{id}` | 查询版本 |
| PUT | `/api/versions/{id}` | 更新版本（草稿态） |
| DELETE | `/api/versions/{id}` | 删除版本（草稿态） |
| POST | `/api/versions/{id}/publish` | 发布版本（`publisher`） |

### 发布记录

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/publishes` | 分页列表（`app_id`/`env_id`/`status`） |
| GET | `/api/publishes/{id}` | 查询发布记录 |
| POST | `/api/publishes/{id}/start` | 开始发布 |
| POST | `/api/publishes/{id}/finish` | 完成发布 |
| POST | `/api/publishes/{id}/cancel` | 取消发布 |
| POST | `/api/publishes/{id}/rollback` | 回滚发布 |

### 订阅 & 统计

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/subscriptions` | 新增订阅 |
| GET | `/api/subscriptions` | 分页列表（`app_id`/`channel`/`status`） |
| GET | `/api/subscriptions/{id}` | 查询订阅 |
| PUT | `/api/subscriptions/{id}` | 更新订阅 |
| DELETE | `/api/subscriptions/{id}` | 删除订阅 |
| GET | `/api/stats/overview` | 全局统计 |

## 测试

```bash
go test ./...
```
