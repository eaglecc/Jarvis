# ADR 0001：使用 Wails 3、Go 与 React

- 状态：已接受
- 日期：2026-12-05

## 背景

Jarvis 需要丰富的聊天界面、透明桌宠、多窗口、本地数据、模型 API 调用和
Windows 原生集成。项目负责人熟悉 Vue/前端和 C++/Qt，并选择使用 Go 作为后端。

备选方案包括：

- Tauri 2 + Rust + React
- Wails 3 + Go + React
- Tauri 外壳 + Go sidecar
- Electron + React + Go 服务

## 决策

使用 Wails 3 作为桌面框架，Go 作为唯一应用后端，React + TypeScript 负责表现层。

不采用 Tauri + Go sidecar，因为：

- Tauri 主机仍需 Rust
- 增加进程、IPC 和打包复杂度
- Jarvis V1 的 Go 能力可以直接由 Wails 承载

不采用 Electron，因为：

- 长期驻留资源更高
- 需要额外携带 Chromium 和 Node 生态
- V1 不需要 Electron 的完整能力

## 后果

正面影响：

- Go 是唯一业务与原生后端语言
- React 负责熟悉的 UI 开发
- Wails v3 原生支持多窗口和生成的 Go/TS 绑定
- 避免维护 Rust 与 Go 两套后端

负面影响：

- Wails v3 的窗口生态与维护历史较 Tauri 新
- Windows 10 透明窗口需要专门验证
- 部分 Win32 点击穿透和全屏检测仍需平台代码
- Wails 生成绑定和事件协议需要版本管理

## 约束

- V1 不启动本地 HTTP 服务
- 只通过 Wails 绑定和事件通信
- Windows 10 兼容性通过 Phase 0 技术验证裁决
- 若验证失败，必须通过新 ADR 修改范围或平台方案
