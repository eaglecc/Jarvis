import { useEffect, useState } from "react";

import type { SettingsView } from "../../bindings/jarvis/internal/transport/wails";
import { JarvisMark } from "../shared/components/JarvisMark";
import {
  deleteAPIKey,
  getSettings,
  saveProvider,
} from "../shared/services/settings-service";
import { clearConversation } from "../shared/services/chat-service";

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
        {section === "memory" && <MemorySettings />}
      </section>
    </main>
  );
}

function ModelSettings() {
  const [settings, setSettings] = useState<SettingsView | null>(null);
  const [baseUrl, setBaseUrl] = useState("");
  const [model, setModel] = useState("");
  const [apiKey, setAPIKey] = useState("");
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    void getSettings()
      .then((loaded) => {
        if (cancelled) {
          return;
        }
        setSettings(loaded);
        setBaseUrl(loaded.baseUrl);
        setModel(loaded.model);
      })
      .catch((loadError: unknown) => {
        if (!cancelled) {
          setError(errorMessage(loadError));
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const saved = await saveProvider({
        baseUrl,
        model,
        apiKey,
        clearApiKey: false,
      });
      setSettings(saved);
      setBaseUrl(saved.baseUrl);
      setModel(saved.model);
      setAPIKey("");
      setMessage(
        saved.configured ? "模型配置已保存" : "配置已保存，但还不能聊天",
      );
    } catch (saveError) {
      setError(errorMessage(saveError));
    } finally {
      setSaving(false);
    }
  }

  async function handleDeleteKey() {
    setSaving(true);
    setError("");
    setMessage("");
    try {
      await deleteAPIKey();
      const refreshed = await getSettings();
      setSettings(refreshed);
      setMessage("API Key 已从 Windows 凭据管理器删除");
    } catch (deleteError) {
      setError(errorMessage(deleteError));
    } finally {
      setSaving(false);
    }
  }

  return (
    <form
      className="settings-card"
      onSubmit={(event) => void handleSubmit(event)}
    >
      <div className="settings-card__heading">
        <div>
          <h2>OpenAI 兼容接口</h2>
          <p>支持云端服务和 Ollama 等本机兼容接口。</p>
        </div>
        <span
          className={`settings-status ${settings?.configured ? "is-ready" : ""}`}
        >
          {settings?.configured ? "已就绪" : "未完成配置"}
        </span>
      </div>

      <label>
        服务地址
        <input
          onChange={(event) => setBaseUrl(event.target.value)}
          placeholder="https://api.example.com/v1"
          spellCheck={false}
          value={baseUrl}
        />
      </label>
      <label>
        模型名称
        <input
          onChange={(event) => setModel(event.target.value)}
          placeholder="provider-model-id"
          spellCheck={false}
          value={model}
        />
      </label>
      <label>
        API Key
        <input
          autoComplete="off"
          onChange={(event) => setAPIKey(event.target.value)}
          placeholder={
            settings?.hasApiKey
              ? "已安全保存；留空保持不变"
              : "云端服务必填，本机服务可留空"
          }
          type="password"
          value={apiKey}
        />
      </label>

      <div className="settings-key-state">
        Windows Credential Manager：
        <strong>{settings?.hasApiKey ? "已有 API Key" : "没有 API Key"}</strong>
      </div>

      {error && (
        <div className="settings-message settings-message--error" role="alert">
          {error}
        </div>
      )}
      {message && (
        <div className="settings-message" role="status">
          {message}
        </div>
      )}

      <div className="settings-actions">
        <button className="settings-button" disabled={saving} type="submit">
          {saving ? "保存中…" : "保存配置"}
        </button>
        {settings?.hasApiKey && (
          <button
            className="settings-button settings-button--secondary"
            disabled={saving}
            onClick={() => void handleDeleteKey()}
            type="button"
          >
            删除 API Key
          </button>
        )}
      </div>

      <div className="settings-notice">
        API Key 只保存在 Windows Credential Manager 中，不写入前端存储、SQLite
        或日志。HTTP 地址仅允许 localhost、127.0.0.1 或 ::1。
      </div>
    </form>
  );
}

function errorMessage(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
}

function MemorySettings() {
  const [confirming, setConfirming] = useState(false);
  const [clearing, setClearing] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  async function handleClear() {
    setClearing(true);
    setError("");
    setMessage("");
    try {
      await clearConversation();
      setMessage("对话历史已清空");
      setConfirming(false);
    } catch (clearError) {
      setError(errorMessage(clearError));
    } finally {
      setClearing(false);
    }
  }

  return (
    <div className="settings-card">
      <h2>记忆保存在本地</h2>
      <p>对话消息保存在本机 SQLite 中。清空会话不会删除模型配置或 API Key。</p>
      <div className="settings-key-state">
        数据库位置：
        <strong>%LocalAppData%\Jarvis\data\jarvis.db</strong>
      </div>

      {error && (
        <div className="settings-message settings-message--error" role="alert">
          {error}
        </div>
      )}
      {message && (
        <div className="settings-message" role="status">
          {message}
        </div>
      )}

      {confirming ? (
        <div className="settings-confirm">
          <p>确认删除全部聊天历史？这个操作不能撤销。</p>
          <div className="settings-actions">
            <button
              className="settings-button settings-button--danger"
              disabled={clearing}
              onClick={() => void handleClear()}
              type="button"
            >
              {clearing ? "清空中…" : "确认清空"}
            </button>
            <button
              className="settings-button settings-button--secondary"
              disabled={clearing}
              onClick={() => setConfirming(false)}
              type="button"
            >
              取消
            </button>
          </div>
        </div>
      ) : (
        <div className="settings-actions">
          <button
            className="settings-button settings-button--danger-outline"
            onClick={() => setConfirming(true)}
            type="button"
          >
            清空对话历史
          </button>
        </div>
      )}
    </div>
  );
}
