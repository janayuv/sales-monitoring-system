import { describe, it, expect, beforeEach } from "vitest";
import {
  LEGACY_ENCRYPTION_KEY_STORAGE,
  getInitialCompanyCode,
  getInitialEncryptionKey,
  persistActiveCompanyProfile,
  purgeLegacyEncryptionKey,
  shouldAutoConnectOnStartup,
} from "../profileSession";

describe("profileSession security helpers", () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it("purges legacy plaintext encryption key from localStorage", () => {
    localStorage.setItem(LEGACY_ENCRYPTION_KEY_STORAGE, "super-secret-prod-pass");
    purgeLegacyEncryptionKey();
    expect(localStorage.getItem(LEGACY_ENCRYPTION_KEY_STORAGE)).toBeNull();
  });

  it("never stores encryption key when persisting active company profile", () => {
    localStorage.setItem(LEGACY_ENCRYPTION_KEY_STORAGE, "stale-secret");
    persistActiveCompanyProfile("ACME");
    expect(localStorage.getItem("active_company_code")).toBe("ACME");
    expect(localStorage.getItem("was_connected")).toBe("true");
    expect(localStorage.getItem(LEGACY_ENCRYPTION_KEY_STORAGE)).toBeNull();
  });

  it("returns empty initial encryption key for non-DEMO profiles even if legacy storage has a value", () => {
    localStorage.setItem("active_company_code", "ACME");
    localStorage.setItem(LEGACY_ENCRYPTION_KEY_STORAGE, "leaked-secret");

    expect(getInitialCompanyCode()).toBe("ACME");
    expect(getInitialEncryptionKey("ACME")).toBe("");
    expect(shouldAutoConnectOnStartup("ACME", "true")).toBe(false);
  });

  it("allows demo default key and auto-connect only for DEMO profile", () => {
    expect(getInitialCompanyCode()).toBe("DEMO");
    expect(getInitialEncryptionKey("DEMO")).toBe("demo1234");
    expect(shouldAutoConnectOnStartup("DEMO", null)).toBe(true);
    expect(shouldAutoConnectOnStartup("DEMO", "false")).toBe(false);
  });
});
