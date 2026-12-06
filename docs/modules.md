# Jarvis V1 模块设计

## 1. 目标目录

迁移到 Go 后的目标结构如下。目录在实施阶段创建，当前文档不代表代码已经存在。

```text
main.go

frontend/
  pet.html
  chat.html
  settings.html
  src/
    pet/
    chat/
    settings/
    shared/
      components/
      contracts/
      services/
      styles/

internal/
  bootstrap/
  transport/wails/
  application/
  domain/
  ports/
  adapters/
    llm/
    logging/
    storage/
    secrets/
  platform/windows/

docs/
docs_learn/
```

## 2. 前端模块

### `frontend/src/pet`

职责：

- 宠物动画和视觉状态
- 单击打开聊天，长按触发原生窗口拖动
- 订阅 `jarvis:pet-state`

依赖：

- React
- Wails 生成的窗口和宠物绑定
- 共享视觉组件

不得依赖：

- 聊天 Provider
- SQLite
- 设置表单

长按手势使用可独立测试的 `pet-press` 控制器：默认阈值 150ms，移动容差 6px。
窗口拖动通过 Window Facade 的 `BeginPetDrag` 进入 Go 平台层，由 Win32
`GetCursorPos`、`GetAsyncKeyState` 和 `SetWindowPos` 跟随左键移动窗口，不在 React
中维护窗口坐标或系统拖动循环。

### `frontend/src/chat`

职责：

- 消息列表
- 输入框和发送状态
- 流式 delta 合并与渲染
- 停止生成
- 错误和重试入口
- Markdown 安全渲染

不得依赖：

- API Key
- 模型 HTTP 细节
- 数据库实现

### `frontend/src/settings`

职责：

- Provider 配置表单
- 测试连接或配置状态显示
- 性格、启动项和隐私选项
- 清空会话确认

不得持久化完整 API Key；只通过 Go Facade 保存。

### `frontend/src/shared/contracts`

职责：

- Wails DTO 对应的 TypeScript 类型
- 事件类型判别联合
- 错误码映射
- 协议版本

Wails 能生成的类型应优先生成；无法生成的事件联合类型可手写并增加契约测试。

### `frontend/src/shared/services`

职责：

- 包装生成的 Go 绑定
- 订阅和清理 Wails 事件
- 对 UI 提供稳定、少量、语义化的函数

React 组件不得到处直接调用底层生成模块。

## 3. Go 模块

### `internal/bootstrap`

职责：

- 读取应用目录
- 初始化日志
- 打开 SQLite 并执行迁移
- 创建 Credential Store、Provider、Repository
- 组装 Application Services
- 创建 Wails Services 和窗口
- 注册生命周期清理

这是组合根。允许它同时依赖具体实现和应用层，其他包不得模仿。

### `internal/transport/wails`

包含：

- `ChatFacade`
- `SettingsFacade`
- `WindowFacade`
- `BootstrapFacade`
- DTO 和 mapper
- 事件发布器

职责：

- 处理 Wails 方法调用
- 转换错误
- 发布进程内事件

规则：

- 不写 SQL
- 不直接发 HTTP
- 不直接读取 Credential Manager
- Facade 方法调用应用层后立即返回或等待明确结果

### `internal/application`

#### `ChatService`

公共用例：

```text
StartChat
CancelChat
GetSnapshot
ClearConversation
```

内部职责：

- 活动请求注册表
- 上下文组装
- Provider 调用
- 事件发布
- 持久化状态转换

#### `SettingsService`

公共用例：

```text
GetSettings
SaveProviderProfile
DeleteAPIKey
SetStartAtLogin
```

#### `WindowService`

公共用例：

```text
ShowPet
OpenChat
OpenSettings
TogglePetVisibility
Quit
```

### `internal/domain`

建议子模块：

- `conversation`：会话和消息
- `provider`：Provider Profile 和校验规则
- `pet`：宠物状态
- `apperror`：稳定错误码

`domain` 只允许使用 Go 标准库。不得导入 Wails、SQL 驱动或平台包。

### `internal/ports`

核心接口：

```go
type ChatProvider interface {
    StreamChat(
        ctx context.Context,
        request ProviderRequest,
        emit func(Delta) error,
    ) error
}

type ConversationRepository interface {
    SaveMessage(ctx context.Context, message domain.Message) error
    RecentMessages(ctx context.Context, conversationID string, limit int) ([]domain.Message, error)
    ClearConversation(ctx context.Context, conversationID string) error
}

type SecretStore interface {
    SaveAPIKey(profileID string, key string) error
    LoadAPIKey(profileID string) (string, error)
    DeleteAPIKey(profileID string) error
}

type EventPublisher interface {
    PublishChat(event ChatEvent)
    PublishPetState(state domain.PetState)
}
```

接口在消费者一侧定义，避免为了实现细节提前设计巨型接口。

### `internal/adapters/llm`

首个实现：

```text
openai_compatible/
```

职责：

- 构建 OpenAI 兼容请求
- 使用 `net/http`
- 解析 SSE
- 处理超时、取消和错误
- 将供应商响应转换为领域 Delta/Error

不得依赖 React、SQLite 或 Credential Manager。

### `internal/adapters/storage`

包含 SQLite Repository 和嵌入式迁移。

职责：

- 事务
- SQL 映射
- 迁移
- 状态恢复

不包含 Prompt、上下文策略或 Provider 选择。

### `internal/adapters/secrets`

职责：

- Windows Credential Manager 封装
- 统一的凭据命名规则
- 不记录密钥内容

### `internal/adapters/logging`

职责：

- 创建 `%LocalAppData%\Jarvis\logs\jarvis.log`
- 使用 `log/slog` 输出结构化 JSON 日志
- 以 2 MiB 为上限轮转，保留一个备份文件
- 在落盘前对 Authorization、Bearer、Cookie 和常见密钥格式脱敏
- 为 Wails `ErrorHandler` 与 `PanicHandler` 提供统一记录入口

不得记录完整用户消息、助手回复、Provider 原始响应或请求 Body。

### `internal/platform/windows`

职责：

- 宠物窗口高级 Win32 属性
- 点击穿透和命中测试
- 任务栏隐藏
- 全屏检测
- 多显示器和 DPI
- 托盘辅助能力

不得包含聊天业务。

## 4. 依赖规则

```text
frontend → Wails 生成绑定
transport/wails → application → domain
application → ports
adapters/platform → domain + 标准库/外部库
bootstrap → 以上所有模块
```

禁止：

- domain 导入 adapters
- adapters 导入 transport
- React 直接导入 Go 源码结构
- ChatService 直接拼 SQL 或读取 Win32
- Provider 负责持久化消息

## 5. 主要接口

### 聊天操作

```text
StartChat(text) → requestId
CancelChat(requestId)
GetConversationSnapshot() → messages + requestState
ClearConversation()
```

### 设置操作

```text
GetSettings() → 脱敏设置
SaveProvider(input) → 校验结果
DeleteAPIKey(profileId)
```

### 应用初始化

```text
GetBootstrapState() → 首次启动、配置状态、版本、平台能力
```

初始化数据不包含 API Key。

## 6. 错误边界

所有跨 Wails 边界的错误必须转换为：

```text
code
message
retryable
details（仅安全信息）
```

UI 根据 `code` 决定展示方式，不解析 Go 错误字符串。

### React 窗口错误边界

宠物、聊天和设置三个入口都使用共享 `AppErrorBoundary`。渲染异常时：

- 显示可重新加载的本地错误页，不显示堆栈或原始异常正文。
- 聊天记录和设置继续保留在本地。
- 通过 `DiagnosticsFacade` 只上报窗口名和固定类别：

```text
window: pet | chat | settings
kind: render_error | unhandled_error | unhandled_rejection
```

前端不得向该接口发送错误消息、组件树、Props、用户输入或模型回复。Go Facade 对
两个字段执行白名单校验，未知值返回配置错误且不写日志。

## 7. 测试边界

- `domain`：表驱动单元测试
- `application`：Fake Provider、Fake Repository、Fake SecretStore
- `adapters/llm`：`httptest` 模拟 SSE、错误和取消
- `adapters/storage`：内存或临时 SQLite
- frontend：纯 reducer、事件合并和错误映射测试
- Wails 窗口：人工与脚本化冒烟测试

## 8. 扩展规则

- 新增 Provider：实现 `ChatProvider` 并更新工厂。
- 新增持久化：优先扩展现有 Repository，不为单个 UI 增加专用 SQL。
- 新增语音：增加独立 application use case 和端口。
- 新增工具：先建立权限模型，不能让 Provider 直接执行系统操作。
- 新增窗口：通过 WindowService 和明确的 React entry 管理。
