# Jarvis V1 整体架构

## 1. 技术基线

| 领域     | 选择                         |
| -------- | ---------------------------- |
| 桌面框架 | Wails v3                     |
| 后端语言 | Go 1.26+                     |
| 前端     | React 19 + TypeScript + Vite |
| WebView  | Microsoft Edge WebView2      |
| 本地数据 | SQLite                       |
| 密钥     | Windows Credential Manager   |
| 模型接口 | OpenAI 兼容流式接口          |
| 目标平台 | Windows 10/11 x64            |

项目使用单个 Wails 桌面应用，不拆分独立后台服务，也不启动本地 HTTP API。
WebView2 仍会创建自己的渲染子进程，但不影响应用逻辑的单进程边界。

## 2. 系统上下文

```mermaid
flowchart TB
  USER["用户"]

  subgraph JARVIS["Jarvis 桌面应用"]
    UI["React + TypeScript\n宠物 / 聊天 / 设置"]
    GO["Go 应用核心\n会话 / 配置 / 平台能力"]
    DB[("SQLite")]
    VAULT[("Credential Manager")]
  end

  CLOUD["OpenAI 兼容云服务"]
  LOCAL["本地 OpenAI 兼容服务"]
  OS["Windows 桌面"]

  USER --> UI
  UI <-->|"Wails Bindings / Events"| GO
  GO <--> DB
  GO <--> VAULT
  GO <-->|"HTTPS / SSE"| CLOUD
  GO <-->|"Loopback HTTP / SSE"| LOCAL
  GO <-->|"窗口 / 托盘 / Win32"| OS
```

## 3. 运行时组件

```mermaid
flowchart LR
  subgraph WEBVIEW["React / WebView2"]
    PET["宠物窗口\n动画、拖动、点击入口"]
    CHAT["聊天窗口\n消息与流式输出"]
    SETTINGS["设置窗口\nProvider 与偏好"]
  end

  subgraph WAILS["Wails 接口层"]
    FACADE["Facades\n类型化 Go 方法"]
    EVENTS["Event Publisher\n请求事件与宠物事件"]
    DTO["DTO / Mapper\n边界数据转换"]
  end

  subgraph APP["Go 应用层"]
    WINSVC["WindowService"]
    CHATSVC["ChatService"]
    SETSVC["SettingsService"]
  end

  subgraph DOMAIN["Go 领域层"]
    CONV["会话与消息"]
    PROFILE["Provider Profile"]
    PETSTATE["宠物状态"]
    ERRORS["统一错误模型"]
  end

  subgraph INFRA["基础设施与平台"]
    PROVIDER["ChatProvider"]
    REPO["ConversationRepository"]
    SECRET["SecretStore"]
    WINDOWS["Windows Platform"]
  end

  PET --> FACADE
  CHAT --> FACADE
  SETTINGS --> FACADE
  FACADE --> DTO
  DTO --> WINSVC
  DTO --> CHATSVC
  DTO --> SETSVC
  WINSVC --> WINDOWS
  CHATSVC --> CONV
  CHATSVC --> PROFILE
  CHATSVC --> PETSTATE
  CHATSVC --> ERRORS
  SETSVC --> PROFILE
  CHATSVC --> PROVIDER
  CHATSVC --> REPO
  CHATSVC --> SECRET
  SETSVC --> REPO
  SETSVC --> SECRET
  CHATSVC --> EVENTS
  WINSVC --> EVENTS
  EVENTS --> PET
  EVENTS --> CHAT
```

## 4. 分层职责

### 4.1 表现层

对应 `frontend/src/pet`、`chat`、`settings`。

职责：

- 展示界面
- 收集输入
- 管理输入框、滚动位置、弹层等窗口内状态
- 调用 Wails 生成的绑定
- 订阅并渲染聊天事件和宠物状态

禁止：

- 保存 API Key
- 直接访问 SQLite
- 直接请求模型 API
- 决定上下文裁剪和请求重试

### 4.2 Wails 接口层

对应 `internal/transport/wails`。

职责：

- 暴露受控的 Facade 方法
- 将 DTO 转换为应用层请求
- 将领域结果转换为前端 DTO
- 将错误转换为稳定错误码
- 发布聊天和宠物事件

该层保持很薄。业务编排不得写在 Facade 中。

### 4.3 应用层

对应 `internal/application`。

`ChatService` 负责：

- 获取当前 Provider 配置
- 读取 API Key
- 保存用户消息
- 读取和裁剪历史上下文
- 启动 Provider 流式请求
- 维护活动请求与取消
- 发布聊天和宠物事件
- 保存最终、取消或失败状态

`SettingsService` 负责：

- 校验 Provider 配置
- 保存非敏感设置
- 写入或删除 Credential Manager 密钥
- 返回脱敏配置

当前实现使用 `%AppData%\Jarvis\settings.json` 保存 Provider 的非敏感配置。API Key
始终只写入 Credential Manager。SQLite 接入后，Provider 配置和会话数据将迁移到
统一的数据存储层。

`WindowService` 负责：

- 创建或复用聊天、设置窗口
- 显示宠物和聊天窗口
- 处理托盘动作
- 协调全屏隐藏和恢复

### 4.4 领域层

对应 `internal/domain`。

职责：

- 定义 `Conversation`、`Message`、`ProviderProfile` 和 `PetState`
- 定义消息状态转换
- 定义统一错误类型
- 定义上下文预算等纯业务规则

领域层不得依赖 Wails、SQLite、HTTP 或 Windows API。

### 4.5 端口层

对应 `internal/ports`，定义应用层所需能力：

- `ChatProvider`
- `ConversationRepository`
- `SecretStore`
- `EventPublisher`
- `WindowPlatform`

端口使用 Go 接口表达，由基础设施实现。

### 4.6 适配层与平台层

对应 `internal/adapters` 和 `internal/platform/windows`。

职责：

- OpenAI 兼容 HTTP/SSE
- SQLite SQL 和迁移
- Credential Manager
- Win32 窗口行为、托盘、DPI 和全屏检测

适配层不得包含会话编排，平台层不得依赖模型 Provider。

## 5. 窗口模型

### 宠物窗口

- 应用启动时创建
- 透明、无边框、置顶、固定尺寸
- 不显示在任务栏
- 只渲染宠物、简单气泡和动画
- 从 Go 接收高层宠物状态
- 聊天窗口打开后保留，不销毁

### 聊天窗口

- 首次需要时创建，之后复用
- 普通桌面窗口
- 作为单个持续会话的主要交互面
- 关闭窗口默认隐藏，应用继续运行
- 主体内容使用 React Markdown，禁用原始 HTML

### 设置窗口

- 首次需要时创建，之后复用
- 普通桌面窗口
- 表单草稿保存在 React 本地状态
- 保存操作由 Go 校验和持久化

## 6. 跨窗口状态

不同 Wails 窗口是独立 WebView，不共享 React Store。权威状态必须位于 Go：

| 状态             | 权威来源                     | 前端职责           |
| ---------------- | ---------------------------- | ------------------ |
| 已保存消息       | SQLite / ChatService         | 展示与本地草稿     |
| 当前活动请求     | ChatService                  | 显示生成和停止按钮 |
| Provider 配置    | SQLite                       | 设置表单副本       |
| API Key 是否存在 | Credential Manager           | 显示已保存/未保存  |
| 宠物状态         | EventPublisher               | 播放对应动画       |
| 窗口位置         | Windows 配置 / WindowService | 仅用于显示         |

聊天事件和宠物事件通过 Wails 事件系统广播。React 必须用 `requestId` 忽略过期事件。

## 7. 聊天数据流

```mermaid
sequenceDiagram
  autonumber
  actor User as 用户
  participant Chat as 聊天窗口
  participant Service as ChatService
  participant DB as SQLite
  participant Vault as Credential Manager
  participant Provider as ChatProvider
  participant Events as EventPublisher
  participant Pet as 宠物窗口

  User->>Chat: 发送文本
  Chat->>Service: StartChat(text)
  Service->>DB: SaveMessage(user)
  Service->>DB: LoadRecentMessages()
  Service->>Vault: LoadAPIKey(profileID)
  Service-->>Chat: requestId
  Service->>Events: pet=thinking
  Events-->>Pet: jarvis:pet-state
  Service->>Provider: StreamChat(context, request)
  loop 流式响应
    Provider-->>Service: delta
    Service->>Events: chat delta
    Events-->>Chat: jarvis:chat
  end
  Service->>DB: SaveMessage(completed/cancelled/failed)
  Service->>Events: chat terminal
  Service->>Events: pet=idle
```

## 8. 请求生命周期与并发

状态机：

```text
Idle
  └─ StartChat → Preparing
       └─ Provider 连接成功 → Streaming
            ├─ completed → Idle
            ├─ cancelled → Idle
            └─ failed → Idle
```

约束：

- V1 同时只运行一个聊天请求。
- `StartChat` 验证通过后立即返回 `requestId`，网络请求在受控 goroutine 中运行。
- 每个请求持有独立 `context.Context` 和 cancel function。
- `Cancel(requestId)` 只能取消当前活动请求。
- 应用退出、数据库关闭前统一取消所有请求。
- 已经收到部分内容的请求不自动重试。
- Provider 仍按网络分片发布 delta；聊天窗口在 24ms 时间窗内合并连续 delta，
  更新 reducer 前先聚合，终态事件到达时强制 flush。

## 9. 事件协议

### 聊天事件

事件名：`jarvis:chat`

```json
{
  "protocolVersion": 1,
  "requestId": "uuid",
  "type": "started | delta | completed | cancelled | failed",
  "delta": "文本增量",
  "error": {
    "code": "network_unavailable",
    "message": "可展示消息"
  }
}
```

### 宠物状态

事件名：`jarvis:pet-state`

```json
{
  "state": "idle | listening | thinking | speaking | sleeping | error"
}
```

事件协议在 TS 和 Go 两侧都需要对应类型或常量，并通过契约测试防止字段漂移。

## 10. 安全边界

- API Key 只由 Go 访问。
- React 只能知道 Key 是否存在。
- 模型请求默认仅允许 HTTPS。
- HTTP 只允许回环地址，用于本地模型。
- 聊天 Markdown 禁止原始 HTML。
- 外链只允许安全协议并交给系统浏览器。
- Release 关闭 DevTools，不启用远程调试。
- 日志不记录请求头、API Key 和完整消息正文；Wails 错误与 panic 在写入滚动文件前
  再次执行凭据脱敏。
- V1 不开放文件、Shell、网络控制或系统工具权限。

## 11. Windows 兼容性与验证结果

Wails v3 支持多窗口、无边框窗口、置顶和 `IgnoreMouseEvents`。官方文档将 Windows
透明背景标为 Windows 11+，而 V1 目标包括 Windows 10。

当前开发环境已验证：

- Wails v3.1 production 构建成功
- 宠物透明窗口可见并定位到主屏右下角
- 点击宠物可以打开聊天窗口
- 单击宠物打开聊天，长按宠物触发原生窗口拖动
- `WM_NCHITTEST` 对宠物轮廓内返回正常命中，对轮廓外返回 `HTTRANSPARENT`
- 聊天窗口完成 Go 流式事件到 React 的显示

Windows 全屏检测不能只依赖 `SHQueryUserNotificationState` 的 `QUNS_BUSY`，因为桌面
没有活动窗口时也可能返回忙碌状态。当前逻辑仅在 D3D 全屏或演示模式下直接隐藏；普通
`QUNS_BUSY` 还必须满足“前台非 Shell 窗口覆盖完整显示器”才隐藏宠物。

仍未验证：

- Windows 10 透明背景和点击穿透
- 多显示器以及 125%/150% DPI
- 全屏应用检测
- 应用长时间运行的 GPU 和内存基线

宠物窗口不显示常驻操作提示文字。前端通过 150ms 长按阈值识别拖动意图；Go 平台层在
左键保持按下期间跟随全局光标位置调用 Win32 `SetWindowPos` 移动宠物窗口，松开左键
后自动结束。短按在 pointer up 后打开聊天，移动超过 6px 会取消本次单击手势。

不能用 `SetWindowRgn` 实现宠物轮廓裁剪；实测会破坏 Wails/WebView2 的
DirectComposition 透明内容。当前实现使用原生 `WM_NCHITTEST` 回调。

Windows 10 通过验证前不得宣称 V1 已在 Windows 10 上支持。

## 12. 扩展方向

后续能力通过新增端口和用例扩展：

- 语音：新增 AudioCapture、ASR、TTS 端口
- 工具调用：新增 ToolRegistry 和权限审批
- 长期记忆：新增 MemoryRepository 和摘要用例
- 多会话：扩展 ConversationRepository 和聊天窗口导航
- 多 Provider：扩展配置结构和工厂

这些能力不得提前混入 V1 代码路径。
