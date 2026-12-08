import { describe, it, expect } from "vitest";
import { formatErrorMessage, isDbNotConnectedError } from "../errorUtils";

describe("errorUtils", () => {
  it("formats serialized Tauri AppError objects cleanly instead of [object Object]", () => {
    expect(
      formatErrorMessage({ code: "ERR_DB_002", message: "No active database connection profile" }),
    ).toBe("[ERR_DB_002] No active database connection profile");

    expect(formatErrorMessage({ message: "Validation failed" })).toBe("Validation failed");
    expect(formatErrorMessage(new Error("Boom"))).toBe("Boom");
    expect(formatErrorMessage("Plain error")).toBe("Plain error");
  });

  it("identifies ERR_DB_002 disconnected-profile errors without masking auth failures", () => {
    expect(
      isDbNotConnectedError({ code: "ERR_DB_002", message: "No active database connection profile" }),
    ).toBe(true);
    expect(
      isDbNotConnectedError({ code: "ERR_DB_002", message: "SQLCipher authentication failed" }),
    ).toBe(false);
    expect(
      isDbNotConnectedError({ code: "ERR_DB_003", message: "Query failed" }),
    ).toBe(false);
    expect(isDbNotConnectedError("No active database connection profile")).toBe(true);
    expect(isDbNotConnectedError(null)).toBe(false);
  });
});
