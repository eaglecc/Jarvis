# Jarvis V1 实施路线图

## 0. 当前状态

2026-12-06：V1 开发阶段暂时冻结。当前提交作为阶段性代码基线；后续默认处理缺陷、
兼容性验证、安装包和发布质量，不继续扩展 V1 功能范围。

- [x] V1 范围确认
- [x] Go + Wails 3 + React 技术方案确认
- [x] 需求与验收标准文档
- [x] 整体架构文档
- [x] 模块、数据和安全设计文档
- [x] Wails v3 production 构建验证
- [x] 透明宠物窗口、拖动和 `WM_NCHITTEST` 点击穿透验证
- [x] Go ↔ Wails ↔ React 流式消息验证
- [ ] Windows 10 透明窗口验证
- [ ] 多显示器与 DPI 验证
- [x] 应用代码迁移到 Go 方案

文档完成后仍需先通过 Phase 0，不能直接假定 Windows 10 透明桌宠可用。

## Phase 0：Windows 窗口技术验证

目标：验证 Wails v3 是否满足 Jarvis 的核心桌面形态。

任务：

- [x] 创建最小 Wails 3 工程
- [x] 宠物窗口透明、无边框、置顶
- [x] 隐藏任务栏入口
- [x] 拖动窗口
- [x] 验证更精确的 Win32 `WM_NCHITTEST` 命中测试
- 测试 Windows 10 和 Windows 11
- 测试多显示器、100%/125%/150% DPI
- [ ] 验证 WebView2 透明内容和资源占用
- 验证全屏应用检测

退出标准：

- 目标 Windows 版本上的行为有明确结论
- 点击穿透方案有最小可运行证明
- 若 Windows 10 不满足，形成“仅支持 Win11”或“增加 Win32 窗口层”的 ADR

## Phase 1：工程迁移与基础骨架

- [x] 用 Wails 3 官方结构替换 Tauri 验证工程
- [x] 建立 Go module、前端包管理和统一构建命令
- [x] 建立 `internal` 分层目录
- [x] 建立 bootstrap 组合根
- [x] 建立宠物、聊天、设置三个 React 入口
- [x] 三个窗口可以创建、显示、隐藏和复用
- [x] 增加 Go/Wails 基础日志与 panic 记录
- [x] 增加 React 窗口错误边界

退出标准：

- [x] 生产构建可启动
- [x] 三个窗口正确加载各自 React 入口
- [x] 开发模式可启动
- 无重复启动实例
- Go 和前端质量检查通过

## Phase 2：Wails 接口与应用骨架

- [x] 定义 Chat、Window Facades
- [x] 定义 DTO、错误码和事件协议
- [x] 建立 EventPublisher
- [x] 建立 ChatService 请求状态机
- [x] 建立 OpenAI 兼容 Provider
- [x] 定义 Settings Facade
- [x] 宠物窗口可接收 thinking/speaking/idle

退出标准：

- [x] React 不直接访问基础设施
- [x] 事件使用 `requestId` 隔离过期响应
- [x] 取消请求的状态转换有测试
- [x] 契约在 Go 与 TypeScript 两侧一致

## Phase 3：设置与安全存储

- [x] Provider 配置表单
- [x] URL、模型名和输入长度校验
- [x] Credential Manager 适配器
- [x] 保存、更新和删除 API Key
- [x] 开机启动设置
- [x] 配置错误和未配置引导

退出标准：

- [x] SQLite、日志、前端 Store 中不存在完整 API Key
- [x] 未配置 Key 时应用不会崩溃
- [x] 设置保存后下一次请求使用新配置

## Phase 4：真实模型聊天

- [x] OpenAI 兼容 Provider
- [x] SSE 流式解析
- [x] 连接、首字节和流空闲超时
- [x] 取消和错误映射
- [x] Markdown 和代码块渲染
- [x] 防止原始 HTML 和危险链接
- [x] 前端 delta 合并
- [x] Provider 同源重定向校验

退出标准：

- [x] 可以完成、取消和失败一次请求
- [x] 部分输出后不会自动重试导致重复
- [x] 宠物状态与请求状态一致
- [x] 错误信息不含密钥或原始敏感响应

## Phase 5：SQLite 与会话恢复

- [x] 嵌入迁移
- [x] conversations/messages/schema_migrations
- [x] 默认持续会话
- [x] 用户消息和助手占位事务
- [x] 终态保存
- [x] 启动修复 `streaming → interrupted`
- [x] 清空会话

退出标准：

- [x] 重启后恢复消息顺序和状态
- [x] 数据库失败返回可处理错误
- [x] 清空后历史不会重新出现
- [x] 迁移可在新旧数据库上重复验证

## Phase 6：桌面集成

- [x] 系统托盘
- [x] 单实例
- [x] 自动启动
- [x] 窗口位置保存
- [x] 多显示器恢复
- [x] 全屏检测与自动隐藏逻辑
- [ ] 全屏游戏/视频的端到端实机验证
- [x] 应用退出时取消请求并清理资源

退出标准：

- [x] 托盘操作覆盖显示、聊天、设置和退出
- [x] 重复启动聚焦已有实例
- [x] 全屏应用结束宠物正确恢复

## Phase 7：硬化与安装包

- 完整单元测试和集成测试
- [x] 前端生产构建
- [x] Wails Release 构建
- [ ] WebView2 Runtime 安装策略
- [ ] 安装包和卸载行为验证
- [ ] 代码签名（公开发布条件，不属于 V1 功能范围）
- [x] 崩溃处理与本地诊断
- [ ] 性能基线记录

退出标准：

- [需求验收场景](requirements.md#7-v1-验收场景)全部通过
- 目标 Windows 版本冒烟测试通过
- 不存在已知的密钥或对话泄漏
- 已知限制被记录

## 质量门槛

每个实施任务至少完成：

```text
gofmt
go vet ./...
go test ./...
前端类型检查
ESLint
Vitest
前端生产构建
Wails 构建或明确说明未验证原因
```

涉及 Windows 窗口的改动必须补充实际平台验证，不能只用单元测试替代。
