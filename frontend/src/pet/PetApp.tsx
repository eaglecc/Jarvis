import { Events } from "@wailsio/runtime";
import { useCallback, useEffect, useMemo, useState } from "react";

import { JarvisPetState } from "../../bindings/events";
import type { PetState } from "../../bindings/jarvis/internal/domain/models";
import { reportFrontendEvent } from "../shared/services/diagnostics-service";
import { beginPetDrag, openAppWindow } from "../shared/services/window-service";
import attentiveCat from "./assets/jarvis-cat-attentive.png";
import idleCat from "./assets/jarvis-cat-idle.png";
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
  const activeExpression =
    petState === "thinking" || petState === "speaking" || petState === "error";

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
        <img
          alt=""
          className={`jarvis-pet__image jarvis-pet__image--idle ${
            activeExpression ? "is-hidden" : "is-visible"
          }`}
          decoding="async"
          draggable={false}
          src={idleCat}
        />
        <img
          alt=""
          className={`jarvis-pet__image jarvis-pet__image--attentive ${
            activeExpression ? "is-visible" : "is-hidden"
          }`}
          decoding="async"
          draggable={false}
          src={attentiveCat}
        />
      </div>
    </main>
  );
}
