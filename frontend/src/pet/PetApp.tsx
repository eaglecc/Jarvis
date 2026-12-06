import { Events } from "@wailsio/runtime";
import { useCallback, useEffect, useMemo, useState } from "react";

import { JarvisPetState } from "../../bindings/events";
import type { PetState } from "../../bindings/jarvis/internal/domain/models";
import { reportFrontendEvent } from "../shared/services/diagnostics-service";
import { beginPetDrag, openAppWindow } from "../shared/services/window-service";
import { createPetPressController } from "./pet-press";

export function PetApp() {
  const [isOpening, setIsOpening] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  const [petState, setPetState] = useState<PetState>("idle" as PetState);

  const openChat = useCallback(async () => {
    if (isOpening) {
      return;
    }

    setIsOpening(true);
    try {
      await openAppWindow("chat");
    } finally {
      setIsOpening(false);
    }
  }, [isOpening]);

  const pressController = useMemo(
    () =>
      createPetPressController({
        onTap: () => {
          void openChat();
        },
        onLongPress: () => {
          void reportFrontendEvent("pet_long_press").catch(() => {
            // Dragging must continue if diagnostic logging is unavailable.
          });
          setIsDragging(true);
          void beginPetDrag().catch(() => {
            setIsDragging(false);
          });
        },
      }),
    [openChat],
  );

  useEffect(
    () =>
      Events.On(JarvisPetState, (event) => {
        setPetState(event.data.state);
      }),
    [],
  );

  const statusText =
    petState === "thinking"
      ? "Jarvis 正在思考"
      : petState === "speaking"
        ? "Jarvis 正在回答"
        : "Jarvis 已就绪";

  return (
    <main className="pet-stage">
      <span aria-live="polite" className="sr-only">
        {statusText}
      </span>

      <div
        aria-label="点击打开与 Jarvis 的对话，长按拖动宠物"
        className={`jarvis-pet jarvis-pet--${petState} ${
          isOpening ? "jarvis-pet--opening" : ""
        } ${isDragging ? "jarvis-pet--dragging" : ""}`}
        onContextMenu={(event) => event.preventDefault()}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            void openChat();
          }
        }}
        onPointerCancel={(event) => {
          pressController.cancel();
          setIsDragging(false);
          if (event.currentTarget.hasPointerCapture(event.pointerId)) {
            event.currentTarget.releasePointerCapture(event.pointerId);
          }
        }}
        onPointerDown={(event) => {
          if (event.button !== 0 || isOpening) {
            return;
          }
          setIsDragging(false);
          event.currentTarget.setPointerCapture(event.pointerId);
          pressController.pointerDown(event.clientX, event.clientY);
        }}
        onPointerMove={(event) => {
          pressController.pointerMove(event.clientX, event.clientY);
        }}
        onPointerUp={(event) => {
          pressController.pointerUp();
          setIsDragging(false);
          if (event.currentTarget.hasPointerCapture(event.pointerId)) {
            event.currentTarget.releasePointerCapture(event.pointerId);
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
