import { afterEach, describe, expect, it, vi } from "vitest";

import { createPetPressController } from "./pet-press";

describe("createPetPressController", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("opens chat for a short press", () => {
    vi.useFakeTimers();
    const onTap = vi.fn();
    const onLongPress = vi.fn();
    const controller = createPetPressController({ onTap, onLongPress });

    controller.pointerDown(100, 100);
    vi.advanceTimersByTime(100);
    controller.pointerUp();

    expect(onTap).toHaveBeenCalledOnce();
    expect(onLongPress).not.toHaveBeenCalled();
  });

  it("starts drag after the long-press threshold without opening chat", () => {
    vi.useFakeTimers();
    const onTap = vi.fn();
    const onLongPress = vi.fn();
    const controller = createPetPressController({ onTap, onLongPress });

    controller.pointerDown(100, 100);
    vi.advanceTimersByTime(150);
    controller.pointerUp();

    expect(onLongPress).toHaveBeenCalledOnce();
    expect(onTap).not.toHaveBeenCalled();
  });

  it("still starts drag after movement when the threshold is reached", () => {
    vi.useFakeTimers();
    const onTap = vi.fn();
    const onLongPress = vi.fn();
    const controller = createPetPressController({ onTap, onLongPress });

    controller.pointerDown(100, 100);
    controller.pointerMove(110, 100);
    vi.advanceTimersByTime(150);
    controller.pointerUp();

    expect(onTap).not.toHaveBeenCalled();
    expect(onLongPress).toHaveBeenCalledOnce();
  });

  it("ignores a cancelled pointer gesture", () => {
    vi.useFakeTimers();
    const onTap = vi.fn();
    const onLongPress = vi.fn();
    const controller = createPetPressController({ onTap, onLongPress });

    controller.pointerDown(100, 100);
    controller.cancel();
    vi.advanceTimersByTime(150);
    controller.pointerUp();

    expect(onTap).not.toHaveBeenCalled();
    expect(onLongPress).not.toHaveBeenCalled();
  });
});
