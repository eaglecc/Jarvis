type TimerHandle = unknown;

interface PetPressOptions {
  onTap: () => void;
  onLongPress: () => void;
  delayMs?: number;
  moveTolerance?: number;
  schedule?: (callback: () => void, delayMs: number) => TimerHandle;
  cancelSchedule?: (handle: TimerHandle) => void;
}

export interface PetPressController {
  pointerDown: (x: number, y: number) => void;
  pointerMove: (x: number, y: number) => void;
  pointerUp: () => void;
  cancel: () => void;
}

export function createPetPressController({
  onTap,
  onLongPress,
  delayMs = 150,
  moveTolerance = 6,
  schedule = (callback, timeout) => setTimeout(callback, timeout),
  cancelSchedule = (handle) =>
    clearTimeout(handle as ReturnType<typeof setTimeout>),
}: PetPressOptions): PetPressController {
  let timer: TimerHandle | null = null;
  let active = false;
  let moved = false;
  let longPressed = false;
  let startX = 0;
  let startY = 0;

  function clearTimer() {
    if (timer === null) {
      return;
    }
    cancelSchedule(timer);
    timer = null;
  }

  function reset() {
    clearTimer();
    active = false;
    moved = false;
    longPressed = false;
  }

  function pointerDown(x: number, y: number) {
    reset();
    active = true;
    startX = x;
    startY = y;
    timer = schedule(() => {
      timer = null;
      if (!active) {
        return;
      }
      longPressed = true;
      onLongPress();
    }, delayMs);
  }

  function pointerMove(x: number, y: number) {
    if (!active || longPressed) {
      return;
    }
    if (Math.hypot(x - startX, y - startY) > moveTolerance) {
      moved = true;
    }
  }

  function pointerUp() {
    if (!active) {
      return;
    }
    const shouldOpenChat = !moved && !longPressed;
    reset();
    if (shouldOpenChat) {
      onTap();
    }
  }

  return {
    pointerDown,
    pointerMove,
    pointerUp,
    cancel: reset,
  };
}
