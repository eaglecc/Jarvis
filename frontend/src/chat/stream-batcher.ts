export const DEFAULT_BATCH_INTERVAL_MS = 24;

type TimerHandle = unknown;

export interface DeltaBatcherOptions {
  onFlush: (id: string, delta: string) => void;
  intervalMs?: number;
  schedule?: (callback: () => void, delayMs: number) => TimerHandle;
  cancelSchedule?: (handle: TimerHandle) => void;
}

export interface DeltaBatcher {
  push: (id: string, delta: string) => void;
  flush: () => void;
  discard: () => void;
}

export function createDeltaBatcher({
  onFlush,
  intervalMs = DEFAULT_BATCH_INTERVAL_MS,
  schedule = (callback, delayMs) => setTimeout(callback, delayMs),
  cancelSchedule = (handle) =>
    clearTimeout(handle as ReturnType<typeof setTimeout>),
}: DeltaBatcherOptions): DeltaBatcher {
  let pendingId: string | null = null;
  let pendingDelta = "";
  let timer: TimerHandle | null = null;

  function cancelTimer() {
    if (timer === null) {
      return;
    }
    cancelSchedule(timer);
    timer = null;
  }

  function reset() {
    cancelTimer();
    pendingId = null;
    pendingDelta = "";
  }

  function flush() {
    cancelTimer();
    if (pendingId === null || pendingDelta === "") {
      reset();
      return;
    }

    const id = pendingId;
    const delta = pendingDelta;
    reset();
    onFlush(id, delta);
  }

  function push(id: string, delta: string) {
    if (!delta) {
      return;
    }
    if (pendingId !== null && pendingId !== id) {
      flush();
    }

    pendingId = id;
    pendingDelta += delta;
    if (timer === null) {
      timer = schedule(flush, intervalMs);
    }
  }

  return {
    push,
    flush,
    discard: reset,
  };
}
