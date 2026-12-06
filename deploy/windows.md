# Windows 部署指南

## 1. 当前部署方式

当前采用便携版部署：

1. 解压 `Jarvis-<version>-windows-amd64.zip`。
2. 确认系统已安装 Microsoft Edge WebView2 Runtime。
3. 双击 `Jarvis.exe`。
4. Jarvis 宠物出现在主屏右下角。
5. 单击宠物打开聊天窗口。
6. 按住宠物约 150ms 后拖动可改变位置。

系统托盘菜单支持：

- 显示或隐藏宠物
- 打开聊天
- 打开设置
- 开机启动开关
- 退出 Jarvis

便携版不会写入系统目录。删除 Jarvis 目录即可卸载；V1 数据层完成后，卸载步骤还会补充
用户数据目录的处理说明。

聊天历史保存在：

```text
%LocalAppData%\Jarvis\data\jarvis.db
```

运行诊断日志保存在：

```text
%LocalAppData%\Jarvis\logs\jarvis.log
```

单个日志文件达到 2 MiB 后会轮转为 `jarvis.log.1`。日志会脱敏常见 API Key 和
Authorization 信息，但仍可能包含请求 ID、模型名称和本机路径；提交问题前应先检查
内容。

卸载时如需同时删除聊天历史，需要在退出 Jarvis 后手动删除该文件。

## 2. 环境要求

- Windows 10 或 Windows 11 x64
- Microsoft Edge WebView2 Runtime

Windows 10 上仍需完成透明桌宠专项验证。在验证通过前，当前已验证平台为 Windows 11。

## 3. 构建发布产物

先准备开发环境：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
cd .\frontend
pnpm install
cd ..
```

生成便携版：

```powershell
.\deploy\build-release.ps1
```

脚本会执行：

1. `wails3 task build`
2. 读取 `build/config.yml` 中的版本
3. 将 `bin/jarvis.exe` 复制到版本化目录
4. 写入版本和运行说明
5. 生成 ZIP
6. 生成 SHA-256 校验文件

产物位于：

```text
deploy/artifacts/
```

## 4. 校验产物

复制到其他机器前，建议校验 ZIP：

```powershell
Get-FileHash .\Jarvis-0.1.0-windows-amd64.zip -Algorithm SHA256
```

与 `SHA256SUMS.txt` 中的值比较。

## 5. 安装包

Wails 工程已经包含 NSIS 模板。生成 `.exe` 安装包前需要：

- 安装 NSIS，确保 `makensis` 在 `PATH` 中。
- 重新执行 Wails 构建。
- 运行：

```powershell
wails3 task package
```

默认产物位于 Wails 的安装包构建目录。正式发布时，应将签名后的安装包复制到
`deploy/artifacts/` 并重新生成 SHA-256。

## 6. 代码签名与 SmartScreen

当前产物未签名。Windows 可能显示 SmartScreen 提示。

正式分发前必须：

- 使用 Authenticode 证书签名。
- 对安装包和可执行文件分别验证签名。
- 保存发布版本、签名证书和 SHA-256。

## 7. 常见问题

### 程序无法启动或显示空白

检查 Microsoft Edge WebView2 Runtime 是否安装。

如果进程启动后立即退出，查看
`%LocalAppData%\Jarvis\logs\jarvis.log` 和 `jarvis.log.1` 中的最后记录。日志中
不应出现 API Key；如发现疑似凭据，请停止分享并先撤销对应 Key。

### 宠物出现在屏幕外

当前版本会根据主屏工作区定位。多显示器和异常 DPI 场景仍待完成专项测试。

### 聊天提示“还没有配置模型服务”

打开设置，填写 OpenAI 兼容服务地址、模型名称和 API Key。本地服务地址可使用
`http://127.0.0.1:<port>/v1`，通常无需 API Key。

### Windows 10 透明背景异常

Wails 文档将透明背景标为 Windows 11+。Windows 10 兼容性仍在验证中，不应直接将当前
便携包作为 Windows 10 正式发行版。
