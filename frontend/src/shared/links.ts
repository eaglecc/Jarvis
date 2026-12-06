export function safeExternalURL(value: string | undefined): string | null {
  if (!value || value.length > 4096) {
    return null;
  }

  try {
    const parsed = new URL(value);
    if (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      !parsed.username &&
      !parsed.password
    ) {
      return parsed.toString();
    }
  } catch {
    return null;
  }
  return null;
}
