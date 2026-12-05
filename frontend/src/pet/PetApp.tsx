import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";

import { JarvisPetState } from "../../bindings/events";
import type { PetState } from "../../bindings/jarvis/internal/domain/models";
import { openAppWindow } from "../shared/services/window-service";

export function PetApp() {
  const [isOpening, setIsOpening] = useState(false);
  const [petState, setPetState] = useState<PetState>("idle" as PetState);

  async function openChat() {
    if (isOpening) {
      return;
    }

    setIsOpening(true);
    try {
      await openAppWindow("chat");
    } finally {
      setIsOpening(false);
    }
  }

  useEffect(
    () =>
      Events.On(JarvisPetState, (event) => {
        setPetState(event.data.state);
      }),
    [],
  );

  const hint =
    petState === "thinking"
      ? "正在想一想…"
      : petState === "speaking"
        ? "正在回答你…"
        : "点我聊天 · 拖动换位置";

  return (
    <main className="pet-stage">
      <div className="pet-hint" aria-live="polite">
        <span className="pet-hint__dot" />
        {hint}
      </div>

      <div
        aria-label="打开与 Jarvis 的对话"
        className={`jarvis-pet jarvis-pet--${petState} ${
          isOpening ? "jarvis-pet--opening" : ""
        }`}
        onClick={() => void openChat()}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            void openChat();
          }
        }}
        role="button"
        tabIndex={0}
      >
        <div className="jarvis-pet__shadow" />
        <div className="jarvis-pet__antenna">
          <span />
        </div>
        <div className="jarvis-pet__body">
          <div className="jarvis-pet__face">
            <span className="jarvis-pet__eye jarvis-pet__eye--left" />
            <span className="jarvis-pet__eye jarvis-pet__eye--right" />
            <span className="jarvis-pet__cheek jarvis-pet__cheek--left" />
            <span className="jarvis-pet__cheek jarvis-pet__cheek--right" />
            <span className="jarvis-pet__mouth" />
          </div>
          <span className="jarvis-pet__badge">J</span>
        </div>
        <div className="jarvis-pet__foot jarvis-pet__foot--left" />
        <div className="jarvis-pet__foot jarvis-pet__foot--right" />
      </div>
    </main>
  );
}
