export const ACTIVE_COMPANY_CODE_STORAGE = "active_company_code";
export const LEGACY_ENCRYPTION_KEY_STORAGE = "active_encryption_key";
export const WAS_CONNECTED_STORAGE = "was_connected";
export const DEMO_COMPANY_CODE = "DEMO";
export const DEMO_PASSPHRASE = "demo1234";

export function purgeLegacyEncryptionKey(): void {
  localStorage.removeItem(LEGACY_ENCRYPTION_KEY_STORAGE);
}

export function getInitialCompanyCode(): string {
  return localStorage.getItem(ACTIVE_COMPANY_CODE_STORAGE) || DEMO_COMPANY_CODE;
}

export function getInitialEncryptionKey(companyCode: string): string {
  return companyCode === DEMO_COMPANY_CODE ? DEMO_PASSPHRASE : "";
}

export function shouldAutoConnectOnStartup(
  companyCode: string,
  wasConnectedFlag: string | null = localStorage.getItem(WAS_CONNECTED_STORAGE),
): boolean {
  return companyCode === DEMO_COMPANY_CODE && wasConnectedFlag !== "false";
}

export function persistActiveCompanyProfile(companyCode: string): void {
  localStorage.setItem(ACTIVE_COMPANY_CODE_STORAGE, companyCode);
  localStorage.setItem(WAS_CONNECTED_STORAGE, "true");
  purgeLegacyEncryptionKey();
}
