import { useEffect, useState } from "react";
import { Cloud, Database, Download, HardDrive, RefreshCw, ShieldCheck, Upload } from "lucide-react";
import { toast } from "sonner";
import {
  MaintenanceApi,
  UpdaterApi,
  type BackupStatus,
  type BuildConstants,
  type DiagnosticsInfo,
  type GDriveBackupFile,
  type GDriveStatus,
  type IntegrityCheckResult,
  type UpdateInfo,
} from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

export function MaintenanceBackupsPage() {
  const [integrity, setIntegrity] = useState<IntegrityCheckResult | null>(null);
  const [backupStatus, setBackupStatus] = useState<BackupStatus | null>(null);
  const [diagnostics, setDiagnostics] = useState<DiagnosticsInfo | null>(null);
  const [gdriveStatus, setGdriveStatus] = useState<GDriveStatus | null>(null);
  const [gdriveFiles, setGdriveFiles] = useState<GDriveBackupFile[]>([]);

  const [backupPassphrase, setBackupPassphrase] = useState("");
  const [oauthClientId, setOauthClientId] = useState("");
  const [oauthClientSecret, setOauthClientSecret] = useState("");
  const [buildInfo, setBuildInfo] = useState<BuildConstants | null>(null);
  const [channel, setChannel] = useState("Production");
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [busy, setBusy] = useState(false);

  const loadAll = async () => {
    try {
      const [bs, diag, gd, bi] = await Promise.all([
        MaintenanceApi.getBackupStatus(),
        MaintenanceApi.getDiagnostics(),
        MaintenanceApi.getGDriveStatus(),
        UpdaterApi.getBuildConstants().catch(() => null),
      ]);
      setBackupStatus(bs);
      setDiagnostics(diag);
      setGdriveStatus(gd);
      setBuildInfo(bi);
      if (gd.connected) {
        const files = await MaintenanceApi.listGDriveBackups().catch(() => []);
        setGdriveFiles(files);
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  useEffect(() => {
    void loadAll();
  }, []);

  const runIntegrityCheck = async () => {
    setBusy(true);
    try {
      const res = await MaintenanceApi.checkIntegrity();
      setIntegrity(res);
      toast[res.integrity_ok && res.foreign_key_errors === 0 ? "success" : "error"](
        `Integrity: ${res.integrity_ok ? "OK" : "FAILED"} | FK errors: ${res.foreign_key_errors}`
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const runLocalBackup = async (useDialog: boolean) => {
    if (backupPassphrase.length < 8) {
      toast.error("Enter an AES-256-GCM backup passphrase (minimum 8 characters)");
      return;
    }
    setBusy(true);
    try {
      const meta = await MaintenanceApi.createEncryptedBackup(backupPassphrase, useDialog);
      if (meta) {
        toast.success(`Encrypted .smsbak created (${(meta.payload_bytes / 1024).toFixed(1)} KB)`);
        await loadAll();
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const runLocalRestore = async () => {
    if (backupPassphrase.length < 8) {
      toast.error("Enter the backup decryption passphrase first");
      return;
    }
    setBusy(true);
    try {
      const meta = await MaintenanceApi.restoreEncryptedBackup(backupPassphrase);
      if (meta) {
        toast.success(`Restored backup for ${meta.company_code} (Schema v${meta.schema_version})`);
        await loadAll();
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleSaveOAuthConfig = async () => {
    setBusy(true);
    try {
      await MaintenanceApi.saveGDriveClientConfig(oauthClientId, oauthClientSecret);
      toast.success("Google OAuth client saved in Windows Credential Manager");
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleConnectGDrive = async () => {
    setBusy(true);
    try {
      const st = await MaintenanceApi.connectGDrive();
      setGdriveStatus(st);
      toast.success("Google Drive linked via OAuth 2.0 PKCE");
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleUploadGDrive = async () => {
    if (backupPassphrase.length < 8) {
      toast.error("Enter an AES-256-GCM backup passphrase (minimum 8 characters)");
      return;
    }
    setBusy(true);
    try {
      const file = await MaintenanceApi.uploadGDriveBackup(backupPassphrase);
      toast.success(`Uploaded encrypted backup ${file.name} to Google Drive`);
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <HardDrive className="w-4 h-4 text-amber-400" />
              AES-256-GCM Local Encrypted Backups
            </CardTitle>
            <CardDescription>
              SQLCipher checkpoint + Argon2id-keyed AES-256-GCM (.smsbak) with verified staging restore.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="text-xs text-slate-400 space-y-1 font-mono bg-slate-950 p-3 rounded-lg border border-slate-800">
              <div>Workspace: {backupStatus?.company_code || "-"}</div>
              <div>Last Backup: {backupStatus?.last_backup_at || "Never"}</div>
              <div>Status: {backupStatus?.is_backup_due ? "Backup Recommended" : "Up to date"}</div>
            </div>

            <div className="space-y-1">
              <label className="text-xs font-semibold text-slate-300">Backup Encryption Passphrase</label>
              <Input
                type="password"
                placeholder="Minimum 8 characters"
                value={backupPassphrase}
                onChange={(e) => setBackupPassphrase(e.target.value)}
              />
            </div>

            <div className="flex flex-wrap gap-2">
              <Button onClick={() => void runLocalBackup(false)} disabled={busy}>
                <Download className="w-4 h-4" /> Quick Backup
              </Button>
              <Button variant="secondary" onClick={() => void runLocalBackup(true)} disabled={busy}>
                Save As...
              </Button>
              <Button variant="outline" onClick={() => void runLocalRestore()} disabled={busy}>
                <Upload className="w-4 h-4" /> Restore Archive
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Cloud className="w-4 h-4 text-sky-400" />
              Google Drive Encrypted Backup (OAuth 2.0 PKCE)
            </CardTitle>
            <CardDescription>
              Tokens sealed in Windows Credential Manager; only AES-256-GCM .smsbak ciphertexts are uploaded.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <Input
                placeholder="Google OAuth Desktop Client ID"
                value={oauthClientId}
                onChange={(e) => setOauthClientId(e.target.value)}
              />
              <Input
                type="password"
                placeholder="Client Secret (optional for PKCE)"
                value={oauthClientSecret}
                onChange={(e) => setOauthClientSecret(e.target.value)}
              />
            </div>
            <div className="flex flex-wrap gap-2">
              <Button variant="secondary" onClick={() => void handleSaveOAuthConfig()} disabled={busy || !oauthClientId}>
                Save OAuth Client
              </Button>
              <Button onClick={() => void handleConnectGDrive()} disabled={busy || !gdriveStatus?.configured}>
                {gdriveStatus?.connected ? "Reconnect Google Drive" : "Connect Google Drive"}
              </Button>
              {gdriveStatus?.connected && (
                <Button onClick={() => void handleUploadGDrive()} disabled={busy}>
                  <Upload className="w-4 h-4" /> Upload Encrypted Backup
                </Button>
              )}
            </div>

            {gdriveFiles.length > 0 && (
              <div className="space-y-2 border-t border-slate-800 pt-3">
                <span className="text-xs font-semibold text-slate-300">Cloud Backups</span>
                <div className="space-y-1.5 max-h-36 overflow-y-auto">
                  {gdriveFiles.map((f) => (
                    <div
                      key={f.id}
                      className="flex items-center justify-between text-xs bg-slate-950 p-2 rounded border border-slate-800"
                    >
                      <span className="font-mono text-slate-200 truncate">{f.name}</span>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={busy || backupPassphrase.length < 8}
                        onClick={() => void MaintenanceApi.restoreGDriveBackup(f.id, backupPassphrase)}
                      >
                        Restore
                      </Button>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Database className="w-4 h-4 text-emerald-400" />
            Database Integrity & Diagnostics
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex gap-2">
            <Button onClick={() => void runIntegrityCheck()} disabled={busy}>
              <ShieldCheck className="w-4 h-4" /> Run Integrity & FK Check
            </Button>
            <Button
              variant="secondary"
              onClick={() => void MaintenanceApi.optimizeDatabase().then(() => toast.success("Database vacuumed"))}
              disabled={busy}
            >
              <RefreshCw className="w-4 h-4" /> Vacuum & Analyze
            </Button>
          </div>

          {integrity && (
            <div className="text-xs font-mono bg-slate-950 p-3 rounded-lg border border-slate-800">
              Integrity: {integrity.integrity_ok ? "OK" : integrity.integrity_messages.join(", ")} | FK Violations:{" "}
              {integrity.foreign_key_errors} | SQLCipher: {integrity.cipher_version} | WAL: {integrity.journal_mode}
            </div>
          )}

          {diagnostics && (
            <div className="grid grid-cols-2 md:grid-cols-5 gap-3 text-xs font-mono text-slate-300">
              <div className="bg-slate-950 p-2.5 rounded border border-slate-800">App: v{diagnostics.app_version}</div>
              <div className="bg-slate-950 p-2.5 rounded border border-slate-800">Runtime: {diagnostics.go_version}</div>
              <div className="bg-slate-950 p-2.5 rounded border border-slate-800">WebView2: {diagnostics.webview_version}</div>
              <div className="bg-slate-950 p-2.5 rounded border border-slate-800">SQLCipher: {diagnostics.cipher_version}</div>
              <div className="bg-slate-950 p-2.5 rounded border border-slate-800">Schema: v{diagnostics.schema_version}</div>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ShieldCheck className="w-4 h-4 text-amber-400" />
            Signed Application Updates (Ed25519 + SHA-256)
          </CardTitle>
          <CardDescription>
            Verifies cryptographic Ed25519 signature and SHA-256 digest before staging any Windows installer.
            {buildInfo && ` Commit ${buildInfo.git_commit} • Build #${buildInfo.build_number}`}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4 text-xs">
          <div className="flex flex-wrap items-center gap-3">
            <select
              aria-label="Update Channel"
              value={channel}
              onChange={(e) => setChannel(e.target.value)}
              className="bg-slate-950 border border-slate-700 rounded px-2.5 py-2 text-slate-100"
            >
              <option value="Production">Production</option>
              <option value="Preview">Preview</option>
              <option value="Internal">Internal</option>
            </select>
            <Button
              disabled={busy}
              onClick={async () => {
                setBusy(true);
                try {
                  const res = await UpdaterApi.checkForUpdates(channel);
                  setUpdateInfo(res);
                  toast[res.available ? "success" : "info"](
                    res.available ? `Update v${res.latest_version} available!` : `Already on latest v${res.current_version}`
                  );
                } catch (err) {
                  toast.error(err instanceof Error ? err.message : String(err));
                } finally {
                  setBusy(false);
                }
              }}
            >
              Check for Updates
            </Button>
            {updateInfo?.available && !updateInfo.verified && (
              <Button
                variant="secondary"
                disabled={busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    const staged = await UpdaterApi.downloadAndStageUpdate();
                    setUpdateInfo(staged);
                    toast.success(`Verified & staged installer for v${staged.latest_version}`);
                  } catch (err) {
                    toast.error(err instanceof Error ? err.message : String(err));
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Download & Verify Update
              </Button>
            )}
            {updateInfo?.verified && (
              <Button
                disabled={busy}
                className="bg-emerald-600 hover:bg-emerald-500"
                onClick={async () => {
                  try {
                    await UpdaterApi.launchStagedInstaller();
                    toast.success("Launched verified installer package.");
                  } catch (err) {
                    toast.error(err instanceof Error ? err.message : String(err));
                  }
                }}
              >
                Install Verified v{updateInfo.latest_version}
              </Button>
            )}
          </div>
          {updateInfo && (
            <div className="p-3 rounded bg-slate-950 border border-slate-800 space-y-1">
              <div className="font-mono text-amber-300">
                Channel: {updateInfo.channel} • Current: v{updateInfo.current_version} • Remote: v{updateInfo.latest_version}
              </div>
              {updateInfo.release_notes && <div className="text-slate-300 whitespace-pre-wrap">{updateInfo.release_notes}</div>}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
