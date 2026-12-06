# Jarvis V1 安全设计

## 1. 安全目标

- API Key 不暴露给 React、SQLite 或日志。
- 模型自定义地址不能访问任意本地协议或危险资源。
- 模型返回内容不能执行脚本或系统操作。
- 应用默认没有文件、Shell 或工具调用权限。
- 错误信息帮助用户处理问题，但不泄漏供应商响应中的敏感内容。

## 2. 信任边界

```text
不可信输入
  ├─ 用户输入
  ├─ Provider 返回文本与错误
  └─ Markdown 中的链接

受信本地组件
  ├─ Go application/domain
  ├─ Credential Manager 适配器
  └─ SQLite 适配器

受控外部服务
  └─ 用户配置的 OpenAI 兼容接口
```

Provider 返回内容始终视为不可信数据，即使服务地址由用户配置。

## 3. API Key

- 只允许 Go 的 SecretStore 读写。
- Wails DTO 只返回 `hasApiKey`，不返回密钥。
- SQLite 不保存 Key、加密后的 Key 或 Key 明文片段。
- 日志、panic 信息和错误包装不得包含 Key。
- 设置页更新 Key 时，空输入表示“保持不变”，清空 Key 使用显式动作。
- 删除 Provider 配置时同步删除对应 Credential Manager 条目。

凭据名称建议：

```text
jarvis/provider/<profile-id>/api-key
```

## 4. Provider URL

默认规则：

- `https://` 始终允许。
- `http://` 只允许 `localhost`、`127.0.0.1` 和 `::1`。
- 禁止 `file:`、`javascript:`、`data:`、`ftp:` 等协议。
- 禁止空 Host、用户信息嵌入和畸形端口。
- HTTP 重定向必须重新校验协议和主机，不能自动跳转到禁用目标。V1 只允许同源
  重定向，最多 10 次；跨源重定向会终止请求。
- V1 不自动访问内网私有地址，除非用户明确配置本机回环地址。

URL 校验放在领域/应用边界，不能只由 React 输入框验证。

## 5. 请求与响应

- 请求使用 Go `net/http`，由 `context.Context` 控制取消和超时。
- 设置连接超时、首字节超时和流空闲超时。
- 限制错误响应读取大小。
- 不把供应商原始响应正文直接展示给用户；转换为安全错误码和短消息。
- 不记录 `Authorization`、请求 Body、完整响应或响应头。
- 用户输入设置最大长度，例如 12,000 字符；UI 和 Go 双侧校验。

## 6. Markdown 与链接

- 禁用原始 HTML。
- 链接目标经过 Go/React 双侧协议检查。
- 外链交给 Windows 默认浏览器打开。
- Go 侧只接受 HTTP/HTTPS 且不含用户信息的绝对 URL，再通过 Windows
  `ShellExecute` 打开。
- 不在应用 WebView 中加载远程网页。
- 不自动执行模型返回的代码块。
- 代码块只做展示和复制。

V1 不开放图片远程加载或任意 iframe。

## 7. WebView 与权限

- 只加载打包的本地 React 资源。
- Release 关闭 DevTools 和远程调试。
- 禁止 WebView 任意导航到外部站点。
- V1 明确拒绝麦克风、摄像头、地理位置、通知和剪贴板读取权限。
- 不向 React 暴露任意文件系统读取能力。
- 不启用 Node.js，因为项目不使用 Electron。

## 8. 日志与诊断

允许记录：

- 请求 ID
- Provider 类型和模型名称
- 状态转换
- 安全错误码
- 耗时和响应消息数量

禁止记录：

- API Key
- Authorization 头
- 完整用户消息和助手回复
- 完整 Provider 响应
- 用户目录之外的敏感路径

日志使用 Go `log/slog` 输出 JSON 行，默认保存到：

```text
%LocalAppData%\Jarvis\logs\jarvis.log
```

单个日志文件达到约 2 MiB 后轮转，并保留一个 `jarvis.log.1` 备份。Wails 系统日志
只记录 WARN 及以上级别，应用生命周期记录 INFO 级别。Wails runtime 错误和应用
panic 会记录安全错误文本与堆栈；写入文件前会脱敏 Bearer Token、Authorization、
Cookie、API Key、GitHub Token 和常见云端密钥格式。日志仍禁止主动写入完整聊天正文
或 Provider 原始响应。V1 不上传日志。

React 窗口异常只允许通过诊断 Facade 上报固定的窗口名和异常类别，不允许上传异常
消息、组件树、Props、输入内容或模型回复。Go 侧对诊断字段执行白名单校验。

开发与自动化测试可用 `JARVIS_LOG_DIR` 覆盖日志目录。

## 9. 数据删除

- “清空会话”删除消息但不删除 API Key。
- “删除 Provider”删除配置及对应 API Key。
- 用户可查看当前数据保存位置。
- 删除操作必须二次确认。
- 删除后 UI 状态立即更新。

## 10. 发布安全

- 正式安装包必须签名。
- Release 构建关闭调试入口。
- 依赖升级需要通过测试并检查安全公告。
- Wails、WebView2 和 Go 版本必须在构建文档中记录。
- V1 暂不实现自动更新；自动更新加入后必须验证签名和来源。

## 11. 威胁与控制

| 威胁                    | 控制                          |
| ----------------------- | ----------------------------- |
| 前端被恶意内容读取 Key  | Key 永不进入前端              |
| SQLite 泄漏 Key         | Key 只进入 Credential Manager |
| 恶意 Markdown 执行脚本  | 禁止原始 HTML，安全链接策略   |
| 自定义 URL 访问本地协议 | 协议和主机白名单              |
| 日志泄漏对话            | 默认日志脱敏                  |
| 模型供应错误信息泄漏    | 映射为稳定错误码              |
| 慢请求卡住应用          | Context、超时和取消           |
| 应用异常退出丢失状态    | 消息终态与启动修复            |
