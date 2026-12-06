# Jarvis V1 数据模型

## 1. 存储边界

V1 使用 SQLite 保存业务数据，使用 Windows Credential Manager 保存 API Key。

当前 SQLite 保存：

- 会话和消息
- Schema 版本
- 窗口位置等非敏感应用设置

后续计划迁移到 SQLite：

- Provider 非敏感配置
- 更多用户偏好

SQLite 禁止保存：

- API Key
- Authorization 请求头
- 完整 HTTP 请求日志
- WebView 凭据

## 2. 逻辑模型

```text
conversations
  1 ───── N messages

schema_migrations
  数据库版本记录

当前 Provider 配置：%AppData%\Jarvis\settings.json
当前 API Key：Windows Credential Manager
```

## 3. 表设计

### `conversations`

| 字段         | 类型      | 说明                            |
| ------------ | --------- | ------------------------------- |
| `id`         | TEXT PK   | UUID                            |
| `title`      | TEXT      | V1 默认显示 Jarvis              |
| `is_default` | INTEGER   | 当前持续会话标记，V1 只能有一个 |
| `created_at` | TEXT      | UTC ISO 8601                    |
| `updated_at` | TEXT      | UTC ISO 8601                    |
| `deleted_at` | TEXT NULL | 为后续软删除预留                |

V1 只有一个持续会话，但仍使用正式表结构，避免将来增加多会话时重做所有消息关联。

约束：

- 同一时间最多一个 `is_default = 1`。
- 默认会话不存在时由启动迁移或 bootstrap 创建。

### `messages`

| 字段                  | 类型      | 说明                          |
| --------------------- | --------- | ----------------------------- |
| `id`                  | TEXT PK   | UUID                          |
| `conversation_id`     | TEXT FK   | 所属会话                      |
| `sequence`            | INTEGER   | 会话内严格排序                |
| `role`                | TEXT      | `system`、`user`、`assistant` |
| `content`             | TEXT      | 消息正文                      |
| `status`              | TEXT      | 消息状态                      |
| `request_id`          | TEXT NULL | 一次聊天请求的关联 ID         |
| `provider_profile_id` | TEXT NULL | 生成该回复时使用的配置        |
| `error_code`          | TEXT NULL | 稳定错误码                    |
| `created_at`          | TEXT      | UTC ISO 8601                  |
| `updated_at`          | TEXT      | UTC ISO 8601                  |

约束：

- `role` 使用 CHECK 限制。
- `status` 使用 CHECK 限制。
- `conversation_id` 外键关联 `conversations.id`。
- 不允许删除仍被当前活动请求引用的消息。

索引：

```text
messages(conversation_id, sequence)
messages(request_id)
messages(conversation_id, status)
```

### `provider_profiles`

> 当前阶段 Provider 配置仍保存在 JSON 文件中；此表是后续统一数据层的目标设计。

| 字段         | 类型    | 说明                   |
| ------------ | ------- | ---------------------- |
| `id`         | TEXT PK | UUID，同时用于凭据命名 |
| `name`       | TEXT    | 显示名称               |
| `base_url`   | TEXT    | 服务地址               |
| `model`      | TEXT    | 模型标识               |
| `is_active`  | INTEGER | 当前使用的配置         |
| `created_at` | TEXT    | UTC ISO 8601           |
| `updated_at` | TEXT    | UTC ISO 8601           |

V1 UI 只显示一个当前配置，但表结构允许以后扩展多个 Provider Profile。

### `app_settings`

当前用于保存窗口位置等非敏感设置：

| 字段         | 类型    | 说明         |
| ------------ | ------- | ------------ |
| `key`        | TEXT PK | 设置键       |
| `value_json` | TEXT    | JSON 编码值  |
| `updated_at` | TEXT    | UTC ISO 8601 |

建议键：

```text
pet.position
pet.visible
app.start_at_login
app.personality
ui.last_window
```

窗口位置应保存显示器标识和逻辑坐标，不能只保存裸屏幕坐标。

### `schema_migrations`

| 字段         | 类型       | 说明         |
| ------------ | ---------- | ------------ |
| `version`    | INTEGER PK | 迁移版本     |
| `name`       | TEXT       | 迁移名称     |
| `applied_at` | TEXT       | UTC ISO 8601 |

迁移 SQL 使用 `go:embed` 随应用发布，不依赖用户目录中的外部脚本。

## 4. 消息状态

```mermaid
stateDiagram-v2
  [*] --> streaming: 请求开始
  streaming --> completed: Provider 正常完成
  streaming --> cancelled: 用户停止
  streaming --> failed: Provider 或网络失败
  streaming --> interrupted: 应用异常退出
  completed --> [*]
  cancelled --> [*]
  failed --> [*]
  interrupted --> [*]
```

允许的状态：

```text
streaming
completed
cancelled
failed
interrupted
```

规则：

- 用户消息创建后直接为 `completed`。
- 助手消息在请求开始时创建为空的 `streaming`。
- 只有状态机允许的目标状态才能写入。
- `completed`、`cancelled`、`failed` 和 `interrupted` 为终态。
- 应用启动时将遗留 `streaming` 批量改为 `interrupted`。

## 5. 一次请求的事务边界

请求真正开始前：

1. 校验配置和输入。
2. 开启事务。
3. 插入用户消息。
4. 插入空的助手 `streaming` 消息。
5. 提交事务。
6. 启动 Provider 请求。

请求结束时：

1. 更新助手消息正文。
2. 写入终态、错误码和更新时间。
3. 更新会话 `updated_at`。
4. 提交事务。
5. 发布终态事件并让宠物回到待机。

如果终端数据库写入失败，UI 仍应收到终态，但应用必须记录安全错误，且下次启动时
允许修复遗留的 `streaming` 记录。

## 6. 上下文读取

V1 上下文由以下部分组成：

1. 角色系统提示词
2. 最近完成或取消的消息
3. 当前用户消息

`failed` 和 `interrupted` 的助手消息默认不进入上下文。历史按 `sequence` 倒序读取，
再按预算裁剪，最终恢复为时间正序。

V1 不使用 embedding 或向量检索。后续长期记忆必须通过独立表和服务加入，不能把
临时摘要直接塞进 `app_settings`。

## 7. 清空会话

清空流程：

1. UI 二次确认。
2. 若存在活动请求，先取消。
3. 在事务中删除当前会话全部消息。
4. 保留默认会话行。
5. 重置 `sequence`。
6. 发布 UI 刷新事件。

Credential Manager 中的 API Key 不因清空会话而删除；删除 Key 是独立设置操作。

## 8. 数据目录与备份

业务数据库、日志和缓存不写入安装目录。

- 数据库：`%LocalAppData%\Jarvis\data\jarvis.db`
- 日志：`%LocalAppData%\Jarvis\logs\jarvis.log`，轮转备份为 `jarvis.log.1`
- WebView2 缓存：由 Wails/WebView2 管理
- Provider 配置：`%AppData%\Jarvis\settings.json`

V1 不提供自动云备份。导出和备份属于后续能力。
