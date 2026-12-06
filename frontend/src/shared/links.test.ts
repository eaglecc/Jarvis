import { describe, expect, it } from "vitest";

import { safeExternalURL } from "./links";

describe("safeExternalURL", () => {
  it("accepts HTTP and HTTPS URLs", () => {
    expect(safeExternalURL("https://example.com/docs")).toBe(
      "https://example.com/docs",
    );
    expect(safeExternalURL("http://localhost:8080")).toBe(
      "http://localhost:8080/",
    );
  });

  it("rejects scripts, local files, and relative URLs", () => {
    expect(safeExternalURL("javascript:alert(1)")).toBeNull();
    expect(safeExternalURL("file:///C:/Windows/System32/calc.exe")).toBeNull();
    expect(
      safeExternalURL("https://user:password@example.com/private"),
    ).toBeNull();
    expect(safeExternalURL("/relative/path")).toBeNull();
    expect(safeExternalURL(undefined)).toBeNull();
  });
});
