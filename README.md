# Jarvis

Jarvis 是一个常驻 Windows 桌面的 2D AI 宠物。V1 将通过用户配置的 OpenAI
兼容接口提供文本聊天，并把会话和隐私数据保存在本地。

## 当前状态

工程已经迁移到 Go 后端，并完成 Phase 0 的主要桌面验证：

- Go 1.26 + Wails v3.1 + React 19 + TypeScript
- Go 多窗口服务与 Wails 自动生成绑定
- 透明宠物窗口、右下角定位、拖动和轮廓点击穿透
- 宠物、聊天、设置三个独立窗口
- Go ChatService 流式事件、聊天取消和宠物状态联动
- 已接入 OpenAI 兼容流式接口和 Windows Credential Manager
- SQLite 保存会话历史，重启后恢复最近上下文
- 支持从设置页清空聊天历史
- 系统托盘、单实例和开机启动
- 宠物窗口位置持久化和多显示器坐标恢复
- 全屏应用期间自动隐藏宠物

Windows 10 透明窗口、多显示器 DPI 实测和正式签名安装包尚未完成。

## 开发

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 task dev
```

生产构建：

```powershell
wails3 task build
```

详细命令与已知限制见 [开发指南](docs/development.md)。

## 部署

构建并生成 Windows 便携版：

```powershell
.\deploy\build-release.ps1
```

部署说明与产物位置见 [deploy/README.md](deploy/README.md)。

## 工程文档

- [文档索引](docs/README.md)
- [V1 需求与验收标准](docs/requirements.md)
- [整体架构](docs/architecture.md)
- [模块设计](docs/modules.md)
- [数据模型](docs/data-model.md)
- [安全设计](docs/security.md)
- [实施路线图](docs/roadmap.md)
- [技术决策](docs/adr/0001-wails-go-react.md)

## 个人学习笔记

- [Jarvis 学习笔记](docs_learn/README.md)

## 协作规则

- [AGENTS.md](AGENTS.md)
