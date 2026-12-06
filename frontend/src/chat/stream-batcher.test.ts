import { afterEach, describe, expect, it, vi } from "vitest";

import { createDeltaBatcher } from "./stream-batcher";

describe("createDeltaBatcher", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("merges deltas received within one scheduling window", () => {
    vi.useFakeTimers();
    const onFlush = vi.fn();
    const batcher = createDeltaBatcher({ onFlush });

    batcher.push("assistant-1", "你");
    batcher.push("assistant-1", "好");
    vi.advanceTimersByTime(24);

    expect(onFlush).toHaveBeenCalledOnce();
    expect(onFlush).toHaveBeenCalledWith("assistant-1", "你好");
  });

  it("flushes pending text immediately before a terminal event", () => {
    vi.useFakeTimers();
    const onFlush = vi.fn();
    const batcher = createDeltaBatcher({ onFlush });

    batcher.push("assistant-1", "最后一段");
    batcher.flush();
    vi.advanceTimersByTime(24);

    expect(onFlush).toHaveBeenCalledOnce();
    expect(onFlush).toHaveBeenCalledWith("assistant-1", "最后一段");
  });

  it("flushes the previous reply before buffering another reply", () => {
    vi.useFakeTimers();
    const onFlush = vi.fn();
    const batcher = createDeltaBatcher({ onFlush });

    batcher.push("assistant-1", "第一条");
    batcher.push("assistant-2", "第二条");
    batcher.flush();

    expect(onFlush).toHaveBeenNthCalledWith(1, "assistant-1", "第一条");
    expect(onFlush).toHaveBeenNthCalledWith(2, "assistant-2", "第二条");
  });

  it("drops pending text when the conversation is reset", () => {
    vi.useFakeTimers();
    const onFlush = vi.fn();
    const batcher = createDeltaBatcher({ onFlush });

    batcher.push("assistant-1", "过期内容");
    batcher.discard();
    vi.advanceTimersByTime(24);

    expect(onFlush).not.toHaveBeenCalled();
  });
});
