import React, { useEffect, useState } from "react";
import { save } from "@tauri-apps/plugin-dialog";
import {
  AlertTriangle,
  CheckCircle,
  LayoutGrid,
  RefreshCw,
  RotateCcw,
  ShieldCheck,
} from "lucide-react";
import { ApiService } from "../../services/api";
import { useToast } from "../../context/ToastContext";
import { BackupStatus } from "../../types/bindings/BackupStatus";
import { MaintenanceResult } from "../../types/bindings/MaintenanceResult";
import DraggableCard, { CardLayoutConfig } from "../DraggableCard";
import { UpdateCard } from "../updater/UpdateCard";
import CompanyProfileForm from "./CompanyProfileForm";

const SETTINGS_STORAGE_KEY = "ember-settings-layout";
const DEFAULT_SETTINGS_LAYOUT: CardLayoutConfig[] = [
  { id: "company_profile", colSpan: 3 },
  { id: "db_switcher", colSpan: 1 },
  { id: "tally_code", colSpan: 1 },
  { id: "db_maintenance", colSpan: 1 },
  { id: "backup_manager", colSpan: 1 },
  { id: "app_updater", colSpan: 1 },
];

export interface SettingsTabProps {
  companyCode: string;
  onCompanyCodeChange: (code: string) => void;
  encryptionKey: string;
  onEncryptionKeyChange: (key: string) => void;
  isConnected: boolean;
  activeFY: string;
  onConnect: () => Promise<void>;
  onConnectDemo: () => Promise<void>;
  onDisconnect: () => Promise<void>;
}

export const SettingsTab: React.FC<SettingsTabProps> = ({
  companyCode,
  onCompanyCodeChange,
  encryptionKey,
  onEncryptionKeyChange,
  isConnected,
  activeFY,
  onConnect,
  onConnectDemo,
  onDisconnect,
}) => {
  const toast = useToast();

  const [settingsLayout, setSettingsLayout] = useState<CardLayoutConfig[]>(() => {
    try {
      const saved = localStorage.getItem(SETTINGS_STORAGE_KEY);
      if (saved) {
        const parsed = JSON.parse(saved);
        if (Array.isArray(parsed) && parsed.length > 0) return parsed;
      }
    } catch (e) {
      console.error(e);
    }
    return DEFAULT_SETTINGS_LAYOUT;
  });

  const [draggedSettingsId, setDraggedSettingsId] = useState<string | null>(null);
  const [maintenanceResult, setMaintenanceResult] = useState<MaintenanceResult | null>(null);
  const [backupStatus, setBackupStatus] = useState<BackupStatus | null>(null);
  const [isCheckingIntegrity, setIsCheckingIntegrity] = useState(false);
  const [isVacuuming, setIsVacuuming] = useState(false);
  const [isBackingUp, setIsBackingUp] = useState(false);
  const [tallyRegisterCode, setTallyRegisterCode] = useState("TF");
  const [isSavingRegisterCode, setIsSavingRegisterCode] = useState(false);

  const loadBackupStatus = async () => {
    try {
      const status = await ApiService.getBackupStatus(companyCode);
      setBackupStatus(status);
    } catch (err) {
      console.error(err);
    }
  };

  const loadTallyRegisterCode = async () => {
    try {
      const val = await ApiService.getAppSetting("tally_register_code", "TF");
      setTallyRegisterCode(val);
    } catch (err) {
      console.error("Failed to load tally register code:", err);
    }
  };

  useEffect(() => {
    if (isConnected) {
      loadBackupStatus();
      loadTallyRegisterCode();
    }
  }, [isConnected, companyCode]);

  const saveSettingsLayout = (newLayout: CardLayoutConfig[]) => {
    setSettingsLayout(newLayout);
    try {
      localStorage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(newLayout));
    } catch (e) {
      console.error(e);
    }
  };

  const resetSettingsLayout = () => {
    saveSettingsLayout(DEFAULT_SETTINGS_LAYOUT);
  };

  const handleSettingsColSpanChange = (id: string, newSpan: 1 | 2 | 3) => {
    saveSettingsLayout(
      settingsLayout.map((item) => (item.id === id ? { ...item, colSpan: newSpan } : item)),
    );
  };

  const handleMoveSettingsCard = (id: string, direction: "prev" | "next") => {
    const idx = settingsLayout.findIndex((item) => item.id === id);
    if (idx === -1) return;
    const targetIdx = direction === "prev" ? idx - 1 : idx + 1;
    if (targetIdx < 0 || targetIdx >= settingsLayout.length) return;

    const newLayout = [...settingsLayout];
    const [movedItem] = newLayout.splice(idx, 1);
    newLayout.splice(targetIdx, 0, movedItem);
    saveSettingsLayout(newLayout);
  };

  const handleSettingsDrop = (targetId: string) => {
    if (!draggedSettingsId || draggedSettingsId === targetId) {
      setDraggedSettingsId(null);
      return;
    }
    const draggedIdx = settingsLayout.findIndex((item) => item.id === draggedSettingsId);
    const targetIdx = settingsLayout.findIndex((item) => item.id === targetId);

    if (draggedIdx !== -1 && targetIdx !== -1) {
      const newLayout = [...settingsLayout];
      const [removed] = newLayout.splice(draggedIdx, 1);
      newLayout.splice(targetIdx, 0, removed);
      saveSettingsLayout(newLayout);
    }
    setDraggedSettingsId(null);
  };

  const handleCheckIntegrity = async () => {
    setIsCheckingIntegrity(true);
    setMaintenanceResult(null);
    try {
      const res = await ApiService.checkDbIntegrity();
      setMaintenanceResult(res);
    } catch (err: any) {
      setMaintenanceResult({
        routine: "PRAGMA integrity_check",
        status: "FAILED",
        details: err.message || String(err),
        duration_ms: 0n as any,
      });
    } finally {
      setIsCheckingIntegrity(false);
    }
  };

  const handleVacuumDb = async () => {
    setIsVacuuming(true);
    setMaintenanceResult(null);
    try {
      const res = await ApiService.vacuumDatabase();
      setMaintenanceResult(res);
    } catch (err: any) {
      setMaintenanceResult({
        routine: "VACUUM & ANALYZE",
        status: "FAILED",
        details: err.message || String(err),
        duration_ms: 0n as any,
      });
    } finally {
      setIsVacuuming(false);
    }
  };

  const handleCreateBackup = async () => {
    const savePath = await save({
      defaultPath: `${companyCode}_backup_${new Date().toISOString().slice(0, 10)}.bak`,
      filters: [{ name: "Backup Files", extensions: ["bak", "db", "sql"] }],
    });

    if (!savePath) return;

    setIsBackingUp(true);
    try {
      await ApiService.createDbBackup(companyCode, activeFY, savePath);
      toast.success("Database backup completed successfully!");
      loadBackupStatus();
    } catch (err: any) {
      toast.error(`Backup failed: ${err.message || err}`);
    } finally {
      setIsBackingUp(false);
    }
  };

  const handleSaveTallyRegisterCode = async () => {
    setIsSavingRegisterCode(true);
    try {
      const codeToSave = tallyRegisterCode.trim().toUpperCase() || "TF";
      await ApiService.setAppSetting("tally_register_code", codeToSave);
      setTallyRegisterCode(codeToSave);
      toast.success(
        `Tally Register Code saved as "${codeToSave}"! This will be written in the "Re Type" column on every generated Tally row.`,
      );
    } catch (err: any) {
      toast.error(`Failed to save register code: ${err.message || err}`);
    } finally {
      setIsSavingRegisterCode(false);
    }
  };

  return (
    <div className="space-y-4 w-full">
      <div className="flex items-center justify-between text-xs px-1">
        <div className="flex items-center gap-2 text-[var(--ember-text-secondary)]">
          <LayoutGrid className="w-4 h-4 text-[var(--ember-primary)]" />
          <span className="font-semibold text-[var(--ember-text-primary)]">Customizable Settings Grid</span>
          <span className="text-[10px] text-[var(--ember-text-muted)] italic">
            (Drag handle to reorder cards • Click 1x/2x/Full to resize)
          </span>
        </div>

        <button
          onClick={resetSettingsLayout}
          className="ember-btn-secondary px-3 py-1.5 text-xs flex items-center gap-1.5 cursor-pointer"
          title="Restore default settings arrangement"
        >
          <RotateCcw className="w-3.5 h-3.5" /> Reset Settings Layout
        </button>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {settingsLayout.map((item) => {
          const idx = settingsLayout.findIndex((l) => l.id === item.id);
          const canMovePrev = idx > 0;
          const canMoveNext = idx < settingsLayout.length - 1;

          const cardProps = {
            id: item.id,
            colSpan: item.colSpan,
            onColSpanChange: handleSettingsColSpanChange,
            onDragStart: setDraggedSettingsId,
            onDragOver: (_e: React.DragEvent, _id: string) => {},
            onDrop: handleSettingsDrop,
            onDragEnd: () => setDraggedSettingsId(null),
            onMove: handleMoveSettingsCard,
            canMovePrev,
            canMoveNext,
            positionIndex: idx,
            totalCards: settingsLayout.length,
            isDragging: draggedSettingsId === item.id,
          };

          switch (item.id) {
            case "company_profile":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Company Profile Master">
                  <CompanyProfileForm isConnected={isConnected} companyCode={companyCode} />
                </DraggableCard>
              );

            case "db_switcher":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Database Connection Switcher">
                  <div className="space-y-4 flex flex-col justify-between flex-1">
                    <div>
                      <p className="text-xs text-[var(--ember-text-muted)] mb-4">
                        Authenticate and switch encrypted SQLite connection profiles.
                      </p>
                      <div className="space-y-3">
                        <div>
                          <label className="block text-xs font-semibold text-[var(--ember-text-secondary)] mb-1">
                            Company Code Profile
                          </label>
                          <input
                            type="text"
                            value={companyCode}
                            onChange={(e) => onCompanyCodeChange(e.target.value.trim().toUpperCase())}
                            disabled={isConnected}
                            className="w-full ember-input p-2.5 text-xs font-mono disabled:opacity-50"
                          />
                        </div>
                        <div>
                          <label className="block text-xs font-semibold text-[var(--ember-text-secondary)] mb-1">
                            SQLCipher Encryption Password
                          </label>
                          <input
                            type="password"
                            value={encryptionKey}
                            onChange={(e) => onEncryptionKeyChange(e.target.value)}
                            disabled={isConnected}
                            className="w-full ember-input p-2.5 text-xs font-mono disabled:opacity-50"
                          />
                        </div>
                      </div>
                    </div>
                    <div className="pt-4 border-t border-[var(--ember-border)] space-y-2">
                      {!isConnected && (
                        <button
                          type="button"
                          onClick={onConnectDemo}
                          className="w-full bg-emerald-700/20 hover:bg-emerald-700/40 text-emerald-300 border border-emerald-600/40 font-semibold text-xs py-2 px-3 rounded-lg transition-colors flex items-center justify-center gap-1.5 cursor-pointer shadow-sm"
                        >
                          <ShieldCheck className="w-3.5 h-3.5 text-emerald-400" />
                          Quick Login to DEMO Account
                        </button>
                      )}
                      {isConnected ? (
                        <button
                          onClick={onDisconnect}
                          className="bg-rose-600 hover:bg-rose-500 text-white font-semibold text-xs px-5 py-2.5 rounded-lg transition-colors flex items-center justify-center gap-1.5 cursor-pointer w-full"
                        >
                          Disconnect Profile Connection
                        </button>
                      ) : (
                        <button
                          onClick={onConnect}
                          className="ember-btn-primary px-5 py-2.5 text-xs cursor-pointer w-full justify-center"
                        >
                          Connect & Authenticate Profile
                        </button>
                      )}
                    </div>
                  </div>
                </DraggableCard>
              );

            case "tally_code":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Tally Register Code Setting">
                  <div className="space-y-4 flex flex-col justify-between flex-1">
                    <div>
                      <h5 className="text-xs font-bold font-mono text-[var(--ember-primary)]">tally_register_code</h5>
                      <p className="text-xs text-[var(--ember-text-muted)] mt-1">
                        Register code (RE) written on every generated Tally export row — unconfirmed upstream constant.
                      </p>
                    </div>
                    <div className="flex items-center gap-3 pt-2">
                      <input
                        type="text"
                        value={tallyRegisterCode}
                        onChange={(e) => setTallyRegisterCode(e.target.value.toUpperCase())}
                        placeholder="TF"
                        className="w-36 ember-input p-2.5 text-sm font-mono font-bold"
                      />
                      <button
                        onClick={handleSaveTallyRegisterCode}
                        disabled={isSavingRegisterCode}
                        className="ember-btn-secondary px-5 py-2.5 text-xs cursor-pointer flex-1 justify-center"
                      >
                        {isSavingRegisterCode ? "Saving..." : "Save"}
                      </button>
                    </div>
                  </div>
                </DraggableCard>
              );

            case "db_maintenance":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Database File Maintenance">
                  <div className="space-y-4 flex flex-col justify-between flex-1">
                    <p className="text-xs text-[var(--ember-text-muted)]">
                      SQLite integrity verification and VACUUM defragmentation.
                    </p>
                    <div className="space-y-3">
                      <div className="bg-[var(--ember-surface-raised)] p-3 rounded-xl border border-[var(--ember-border)] space-y-2">
                        <h5 className="text-xs font-bold text-[var(--ember-text-primary)] flex items-center gap-1.5">
                          <CheckCircle className="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" /> Integrity Check
                        </h5>
                        <button
                          onClick={handleCheckIntegrity}
                          disabled={isCheckingIntegrity}
                          className="w-full ember-btn-secondary py-1.5 text-xs cursor-pointer flex items-center justify-center gap-2"
                        >
                          {isCheckingIntegrity ? "Verifying..." : "Run PRAGMA Integrity Check"}
                        </button>
                      </div>
                      <div className="bg-[var(--ember-surface-raised)] p-3 rounded-xl border border-[var(--ember-border)] space-y-2">
                        <h5 className="text-xs font-bold text-[var(--ember-text-primary)] flex items-center gap-1.5">
                          <RefreshCw className="w-3.5 h-3.5 text-[var(--ember-primary)]" /> Storage Defrag
                        </h5>
                        <button
                          onClick={handleVacuumDb}
                          disabled={isVacuuming}
                          className="w-full ember-btn-primary py-1.5 text-xs cursor-pointer flex items-center justify-center gap-2"
                        >
                          {isVacuuming ? "Optimizing..." : "Execute VACUUM & ANALYZE"}
                        </button>
                      </div>
                    </div>
                    {maintenanceResult && (
                      <div
                        className={`p-3 rounded-xl border text-[11px] ${
                          maintenanceResult.status === "HEALTHY" || maintenanceResult.status === "OPTIMIZED"
                            ? "bg-emerald-500/10 border-emerald-500/30 text-emerald-800 dark:text-emerald-200"
                            : "bg-rose-500/10 border-rose-500/30 text-rose-800 dark:text-rose-200"
                        }`}
                      >
                        <div className="font-bold">
                          {maintenanceResult.routine} [{maintenanceResult.status}]
                        </div>
                        <p className="mt-0.5">{maintenanceResult.details}</p>
                      </div>
                    )}
                  </div>
                </DraggableCard>
              );

            case "backup_manager":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Backup & Recovery Manager">
                  <div className="space-y-4 flex flex-col justify-between flex-1">
                    <p className="text-xs text-[var(--ember-text-muted)]">
                      Export encrypted database backups for disaster recovery.
                    </p>

                    {backupStatus && backupStatus.is_backup_due && (
                      <div className="bg-amber-500/10 border border-amber-500/30 rounded-xl p-3 flex gap-2 text-amber-800 dark:text-amber-200 text-xs">
                        <AlertTriangle className="w-4 h-4 flex-shrink-0 text-amber-600 dark:text-amber-400 mt-0.5" />
                        <div>
                          <h5 className="font-bold">Backup Recommended</h5>
                          <p className="text-[11px] mt-0.5">
                            {backupStatus.days_since_backup} days since last recorded backup.
                          </p>
                        </div>
                      </div>
                    )}

                    <div className="bg-[var(--ember-surface-raised)] p-3 rounded-xl border border-[var(--ember-border)] space-y-2">
                      <div className="text-[11px] text-[var(--ember-text-muted)] font-mono">
                        <p>Profile: {companyCode}</p>
                        <p>
                          Last:{" "}
                          {backupStatus?.last_backup_at
                            ? new Date(backupStatus.last_backup_at).toLocaleDateString()
                            : "Never"}
                        </p>
                      </div>
                      <button
                        onClick={handleCreateBackup}
                        disabled={isBackingUp}
                        className="ember-btn-primary px-4 py-2 text-xs flex items-center justify-center gap-2 cursor-pointer w-full"
                      >
                        {isBackingUp ? "Compiling Backup..." : "Create Instant Backup"}
                      </button>
                    </div>
                  </div>
                </DraggableCard>
              );

            case "app_updater":
              return (
                <DraggableCard key={item.id} {...cardProps} title="Application Updater">
                  <UpdateCard />
                </DraggableCard>
              );

            default:
              return null;
          }
        })}
      </div>
    </div>
  );
};
