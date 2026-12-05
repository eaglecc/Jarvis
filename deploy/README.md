# Jarvis 部署

本目录保存 Jarvis 的部署文档、打包脚本和本地发布产物。

```text
deploy/
  README.md                 部署总览
  windows.md                Windows 部署与运行说明
  build-release.ps1         构建并生成便携版产物
  artifacts/                本地生成，不提交 Git
    Jarvis-<version>-windows-amd64/
    Jarvis-<version>-windows-amd64.zip
    SHA256SUMS.txt
```

## 一键生成

从工程根目录运行：

```powershell
.\deploy\build-release.ps1
```

跳过重新构建，直接归档现有的 `bin/jarvis.exe`：

```powershell
.\deploy\build-release.ps1 -SkipBuild
```

## 当前发布形态

- Windows x64 便携版目录
- Windows x64 便携版 ZIP
- SHA-256 校验文件

当前机器未安装 NSIS，因此暂未生成 `.exe` 安装包。安装包构建说明见
[Windows 部署文档](windows.md)。

## 当前限制

- Jarvis V1 尚在开发中。
- 已接入 OpenAI 兼容 Provider 和 Windows Credential Manager。
- 已接入 SQLite 会话历史。
- 已接入托盘、单实例、开机启动、位置恢复和全屏避让。
- 可执行文件尚未做 Authenticode 代码签名。
