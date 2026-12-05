import { useState } from "react";

import { JarvisMark } from "../shared/components/JarvisMark";

type Section = "model" | "companion" | "memory";

const sectionTitles: Record<Section, string> = {
  model: "模型服务",
  companion: "Jarvis 性格",
  memory: "记忆与隐私",
};

export function SettingsApp() {
  const [section, setSection] = useState<Section>("model");

  return (
    <main className="settings-shell">
      <aside className="settings-sidebar">
        <div className="settings-brand">
          <JarvisMark size="medium" />
          <div>
            <strong>Jarvis</strong>
            <span>设置</span>
          </div>
        </div>

        <nav aria-label="设置分类">
          {(Object.keys(sectionTitles) as Section[]).map((item) => (
            <button
              className={section === item ? "is-active" : ""}
              key={item}
              onClick={() => setSection(item)}
              type="button"
            >
              {sectionTitles[item]}
            </button>
          ))}
        </nav>
      </aside>

      <section className="settings-content">
        <header>
          <p>JARVIS / SETTINGS</p>
          <h1>{sectionTitles[section]}</h1>
        </header>

        {section === "model" && <ModelSettings />}
        {section === "companion" && (
          <div className="settings-card">
            <h2>性格由你定义</h2>
            <p>
              下一阶段将在这里配置 Jarvis
              的语气、边界和名字。当前工程已经预留独立入口。
            </p>
          </div>
        )}
        {section === "memory" && (
          <div className="settings-card">
            <h2>记忆先存在本地</h2>
            <p>会话与长期记忆将存入 SQLite，并提供查看、导出与删除能力。</p>
          </div>
        )}
      </section>
    </main>
  );
}

function ModelSettings() {
  return (
    <div className="settings-card">
      <div className="settings-card__heading">
        <div>
          <h2>OpenAI 兼容接口</h2>
          <p>后续可接入云端模型、Ollama 或其他兼容服务。</p>
        </div>
        <span className="settings-status">下一阶段接入</span>
      </div>

      <label>
        服务地址
        <input disabled placeholder="https://your-provider.example/v1" />
      </label>
      <label>
        模型名称
        <input disabled placeholder="provider-model-id" />
      </label>
      <label>
        API Key
        <input disabled placeholder="将由 Windows 凭据管理器安全保存" />
      </label>

      <div className="settings-notice">
        当前聊天使用 Go 侧的本地演示 Provider，用于验证流式消息、窗口通信和
        React 状态链路。密钥不会进入前端存储。
      </div>
    </div>
  );
}
