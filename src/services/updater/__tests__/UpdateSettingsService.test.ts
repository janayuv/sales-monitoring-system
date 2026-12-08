import { describe, it, expect, vi, beforeEach } from "vitest";

const { invokeMock } = vi.hoisted(() => {
  (window as any).__TAURI_INTERNALS__ = {};
  return {
    invokeMock: vi.fn(),
  };
});

vi.mock("@tauri-apps/api/core", () => ({
  invoke: invokeMock,
}));

import { UpdateSettingsService } from "../UpdateSettingsService";

describe("UpdateSettingsService", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("uses defaults silently without console.warn when DB profile is not connected yet", async () => {
    const warnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});
    invokeMock.mockRejectedValue({
      code: "ERR_DB_002",
      message: "No active database connection profile",
    });

    const channel = await UpdateSettingsService.getChannel();
    expect(channel).toBe("Production");

    await UpdateSettingsService.setChannel("Preview");
    const cached = await UpdateSettingsService.getChannel();
    expect(cached).toBe("Preview");

    expect(warnSpy).not.toHaveBeenCalled();
    warnSpy.mockRestore();
  });

  it("logs formatted error message when an unexpected DB error occurs", async () => {
    const warnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});
    invokeMock.mockRejectedValue({
      code: "ERR_DB_003",
      message: "Database I/O failure",
    });

    const schedule = await UpdateSettingsService.getCheckSchedule();
    expect(schedule).toBe("startup");
    expect(warnSpy).toHaveBeenCalledTimes(1);
    expect(warnSpy.mock.calls[0][1]).toBe("[ERR_DB_003] Database I/O failure");

    warnSpy.mockRestore();
  });
});
