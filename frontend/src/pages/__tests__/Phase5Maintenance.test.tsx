import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { MaintenanceBackupsPage } from "@/pages/MaintenanceBackupsPage";
import { MaintenanceApi, UpdaterApi } from "@/lib/ipc";

vi.mock("@/lib/ipc", () => ({
  MaintenanceApi: {
    getBackupStatus: vi.fn(),
    getDiagnostics: vi.fn(),
    getGDriveStatus: vi.fn(),
    listGDriveBackups: vi.fn(),
    checkIntegrity: vi.fn(),
    optimizeDatabase: vi.fn(),
    createEncryptedBackup: vi.fn(),
    restoreEncryptedBackup: vi.fn(),
  },
  UpdaterApi: {
    getBuildConstants: vi.fn(),
    checkForUpdates: vi.fn(),
    downloadAndStageUpdate: vi.fn(),
    launchStagedInstaller: vi.fn(),
  },
}));

describe("Phase 5 Maintenance & Signed Updater UI", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("displays WebView2 diagnostics and verifies signed update staging workflow", async () => {
    const user = userEvent.setup();
    vi.mocked(MaintenanceApi.getBackupStatus).mockResolvedValue({
      company_code: "ACME",
      days_since_backup: 1,
      is_backup_due: false,
    });
    vi.mocked(MaintenanceApi.getDiagnostics).mockResolvedValue({
      app_version: "2.0.0",
      build_date: "2026-12-07",
      git_commit: "abc1234",
      go_version: "go1.26.2",
      os: "windows",
      arch: "amd64",
      base_dir: "C:/Users/Test/AppData/Local/SalesMonitoringSystemNext",
      database_dir: "db",
      backup_dir: "backups",
      log_dir: "logs",
      cipher_version: "4.6.1 community",
      journal_mode: "wal",
      schema_version: 2,
      webview_version: "131.0.2903.51",
    });
    vi.mocked(MaintenanceApi.getGDriveStatus).mockResolvedValue({ configured: false, connected: false });
    vi.mocked(UpdaterApi.getBuildConstants).mockResolvedValue({
      app_version: "2.0.0",
      build_date: "2026-12-07",
      git_commit: "abc1234",
      build_number: "42",
      go_version: "go1.26.2",
      target_os: "windows",
      target_arch: "amd64",
      update_key_configured: true,
    });
    vi.mocked(UpdaterApi.checkForUpdates).mockResolvedValue({
      available: true,
      current_version: "2.0.0",
      latest_version: "2.1.0",
      channel: "Preview",
      pub_date: "2026-12-07T00:00:00Z",
      release_notes: "Includes GSTR-1 enhancement",
      download_url: "https://example.invalid/setup.exe",
      expected_sha256: "deadbeef",
      signature: "sig",
      staged_file_path: "",
      verified: false,
    });
    vi.mocked(UpdaterApi.downloadAndStageUpdate).mockResolvedValue({
      available: true,
      current_version: "2.0.0",
      latest_version: "2.1.0",
      channel: "Preview",
      pub_date: "2026-12-07T00:00:00Z",
      release_notes: "Includes GSTR-1 enhancement",
      download_url: "https://example.invalid/setup.exe",
      expected_sha256: "deadbeef",
      signature: "sig",
      staged_file_path: "C:/updates/setup.exe",
      verified: true,
    });

    render(<MaintenanceBackupsPage />);

    await waitFor(() => expect(screen.getByText(/131.0.2903.51/)).toBeInTheDocument());
    await user.selectOptions(screen.getByLabelText("Update Channel"), "Preview");
    await user.click(screen.getByText("Check for Updates"));

    await waitFor(() => expect(screen.getByText("Download & Verify Update")).toBeInTheDocument());
    expect(screen.getByText("Includes GSTR-1 enhancement")).toBeInTheDocument();

    await user.click(screen.getByText("Download & Verify Update"));
    await waitFor(() => expect(screen.getByText("Install Verified v2.1.0")).toBeInTheDocument());
  });
});
