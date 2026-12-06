# Jarvis 开发指南

## 环境

- Windows 10/11 x64
- Go 1.26+
- Wails CLI v3.1+
- Node.js 22+
- pnpm 10+
- Microsoft Edge WebView2 Runtime

安装 Wails CLI：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

确保 `%USERPROFILE%\go\bin` 在 `PATH` 中。

## 目录

```text
main.go                      Go/Wails 启动入口
internal/
  bootstrap/                 组合根和依赖装配
  domain/                    稳定领域类型
  application/               聊天与窗口用例
  ports/                     应用层接口
  adapters/llm/openai/       OpenAI 兼容流式 Provider
  adapters/logging/          结构化、轮转与脱敏日志
  adapters/secrets/          Windows Credential Manager
  adapters/storage/          Provider 配置持久化
  adapters/storage/sqlite/   会话、消息、迁移与恢复
  platform/windows/          Wails 窗口与 Win32 命中测试
  transport/wails/           Go Facade、DTO 和事件
frontend/
  src/pet/                   宠物窗口
  src/chat/                  聊天窗口
  src/settings/              设置窗口
  bindings/                  Wails 自动生成绑定，不手工编辑
  dist/                      Vite 生成资产，由 Go 嵌入
```

## 常用命令

从工程根目录运行：

```powershell
wails3 task dev
wails3 task build
```

只检查前端：

```powershell
cd frontend
pnpm run check
```

只检查 Go：

```powershell
gofmt -w .
go test ./...
go vet ./...
```

重新生成 Wails 绑定：

```powershell
wails3 generate bindings -clean=true -ts -i
```

启动本地 OpenAI 兼容测试服务：

```powershell
go run .\tools\mock-openai -addr 127.0.0.1:18473
```

在设置中填写 `http://127.0.0.1:18473/v1`，模型名可填任意值，本机地址无需 API Key。

## 构建注意事项

- `frontend/bindings` 是生成代码，不手工修改。
- 应用图标源文件为 `build/appicon.png`，可通过
  `.\build\generate-appicon.ps1` 重新生成。
- 替换图标后运行
  `wails3 generate icons -input build/appicon.png -windowsfilename build/windows/icon.ico`
  更新 Windows ICO；正式构建也会按任务依赖自动刷新。
- `frontend/dist/index.html` 必须存在。Wails 的嵌入资源服务器以资产根目录中的
  `index.html` 作为入口检测条件；缺失时所有窗口都会显示资源错误页。
- 不要对宠物窗口使用 `SetWindowRgn`。实测会破坏 Wails/WebView2 的
  DirectComposition 透明内容。
- 宠物透明区域使用平台层 `WM_NCHITTEST` 返回 `HTTRANSPARENT`。
- UI 修改完成后至少执行一次 Wails production 构建。

## 开发诊断开关

以下环境变量只用于开发和 Windows UI 自动化，不属于正式用户配置：

```powershell
$env:JARVIS_SHOW_CHAT = "1"
$env:JARVIS_SHOW_PET_IN_TASKBAR = "1"
$env:JARVIS_DISABLE_FULLSCREEN_HIDE = "1"
$env:JARVIS_CONFIG_DIR = "$PWD\.artifacts\test-config"
$env:JARVIS_DATA_DIR = "$PWD\.artifacts\test-data"
$env:JARVIS_LOG_DIR = "$PWD\.artifacts\test-logs"
```

- `JARVIS_SHOW_CHAT=1`：启动时直接显示聊天窗口。
- `JARVIS_SHOW_PET_IN_TASKBAR=1`：让透明宠物窗口进入任务栏，便于目标窗口工具识别。
- `JARVIS_DISABLE_FULLSCREEN_HIDE=1`：禁用全屏自动隐藏，便于桌面 UI 自动化。
- `JARVIS_CONFIG_DIR`：覆盖非敏感设置目录，用于隔离测试。
- `JARVIS_DATA_DIR`：覆盖 SQLite 数据目录，用于隔离测试。
- `JARVIS_LOG_DIR`：覆盖日志目录，用于隔离测试。

正式启动时不要设置这些变量。

## 当前限制

- 已接入 OpenAI 兼容 Provider 和 Windows Credential Manager。
- 已接入 SQLite 会话历史。
- 已接入托盘、单实例、开机启动、位置恢复和全屏避让。
- 已接入 delta 合并渲染、脱敏滚动日志与 Wails panic 记录。
- Windows 10 与多显示器 DPI 仍需实机验证。
- 全屏检测逻辑已有测试，但尚未覆盖真实游戏和视频端到端场景。
- `QUNS_BUSY` 会结合前台窗口和显示器边界判断，避免空桌面时误隐藏宠物。
- Windows 10 透明窗口尚未实机验证。
