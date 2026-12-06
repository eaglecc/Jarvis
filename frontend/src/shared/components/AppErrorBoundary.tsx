import { Component, type ErrorInfo, type ReactNode } from "react";

import { reportFrontendFailureOnce } from "../diagnostics";
import type { FrontendWindow } from "../services/diagnostics-service";
import { JarvisMark } from "./JarvisMark";
import "./app-error-boundary.css";

interface AppErrorBoundaryProps {
  children: ReactNode;
  windowName: FrontendWindow;
}

interface AppErrorBoundaryState {
  failed: boolean;
}

export class AppErrorBoundary extends Component<
  AppErrorBoundaryProps,
  AppErrorBoundaryState
> {
  state: AppErrorBoundaryState = { failed: false };

  static getDerivedStateFromError(): AppErrorBoundaryState {
    return { failed: true };
  }

  componentDidCatch(_error: Error, info: ErrorInfo) {
    reportFrontendFailureOnce(this.props.windowName, "render_error");
    if (import.meta.env.DEV) {
      console.error(
        `[Jarvis:${this.props.windowName}] interface render failure`,
        info.componentStack,
      );
    }
  }

  render() {
    if (!this.state.failed) {
      return this.props.children;
    }

    return (
      <main
        aria-live="assertive"
        className={`app-error app-error--${this.props.windowName}`}
        role="alert"
      >
        <section className="app-error__card">
          <JarvisMark
            size={this.props.windowName === "pet" ? "small" : "medium"}
          />
          <p className="app-error__eyebrow">JARVIS RECOVERY</p>
          <h1>界面需要重新加载</h1>
          <p className="app-error__message">
            这个窗口遇到了意外错误。聊天记录和设置仍保存在本地。
          </p>
          <button
            className="app-error__button"
            onClick={() => window.location.reload()}
            type="button"
          >
            重新加载界面
          </button>
          {this.props.windowName !== "pet" && (
            <small>如果问题持续，请查看本地 logs 目录中的 jarvis.log。</small>
          )}
        </section>
      </main>
    );
  }
}
