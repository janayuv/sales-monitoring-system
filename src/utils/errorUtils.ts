export interface SerializedAppError {
  code?: unknown;
  message?: unknown;
}

/**
 * Extracts a human-readable message from Tauri `{ code, message }` rejections,
 * `Error` instances, strings, or arbitrary values so DevTools/toasts never show `[object Object]`.
 */
export function formatErrorMessage(err: unknown): string {
  if (typeof err === "string") {
    return err;
  }
  if (err instanceof Error) {
    return err.message || err.name;
  }
  if (typeof err === "object" && err !== null) {
    const maybe = err as SerializedAppError;
    const msg = typeof maybe.message === "string" ? maybe.message.trim() : "";
    const code = typeof maybe.code === "string" ? maybe.code.trim() : "";
    if (code && msg) {
      return `[${code}] ${msg}`;
    }
    if (msg) {
      return msg;
    }
    try {
      return JSON.stringify(err);
    } catch {
      return String(err);
    }
  }
  return String(err);
}

/**
 * Returns true specifically when a Tauri command failed because no company
 * database profile has been opened yet (`No active database connection profile`),
 * distinguishing an unlocked/boot state from real SQLCipher/file open failures.
 */
export function isDbNotConnectedError(err: unknown): boolean {
  if (typeof err === "string") {
    return err.includes("No active database connection profile");
  }
  if (typeof err === "object" && err !== null) {
    const maybe = err as SerializedAppError;
    const msg = typeof maybe.message === "string" ? maybe.message : "";
    if (msg.includes("No active database connection profile")) {
      return true;
    }
  }
  return false;
}
