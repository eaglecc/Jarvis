# Jarvis 文档

这里是 Jarvis 团队确认后的需求、架构、模块、数据和交付文档。代码实现应与这些
文档保持一致；如果必须偏离，应先记录原因并更新文档。

## 当前状态

- V1 产品范围已确认。
- 技术方案已切换并实现为 Go + Wails 3 + React。
- Phase 0 主要桌面能力已在当前 Windows 开发机验证。
- 应用代码已完成 Wails 工程迁移和首个流式聊天纵向切片。
- 真实模型、SQLite、Credential Manager 和系统托盘尚未实现。

## 文档索引

- [需求与验收标准](requirements.md)
- [整体架构](architecture.md)
- [模块设计](modules.md)
- [数据模型](data-model.md)
- [安全设计](security.md)
- [开发指南](development.md)
- [实施路线图](roadmap.md)
- [技术决策记录](adr/)

## V1 关键决策

- Windows 10/11 x64 是目标平台，但透明桌宠在 Windows 10 上必须先通过技术验证。
- 使用单个 Wails 桌面应用，不拆分独立后台服务。
- Go 是唯一应用后端，模型请求、密钥、持久化和 Windows 集成均位于 Go。
- React 按宠物、聊天、设置三个入口构建，跨窗口状态由 Go 统一管理。
- V1 使用一个持续会话，支持 Markdown 和代码块，不启用原始 HTML。
- V1 只有文本聊天，不包含语音、系统工具调用、多会话和长期向量记忆。

## 文档维护

- `docs/` 是工程文档，由团队共同维护。
- `docs_learn/` 是用户个人学习笔记，AI 默认只读。
- 影响长期维护的选择写入 `docs/adr/`。
- 尚未验证的能力必须标记为风险或待办，不能写成已实现。
