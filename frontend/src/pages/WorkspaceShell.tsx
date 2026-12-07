import { Link, Outlet, useLocation } from "react-router";
import {
  LayoutDashboard,
  FileSpreadsheet,
  Users,
  FileMinus,
  FilePlus,
  Search,
  UploadCloud,
  BarChart3,
  ShieldAlert,
  Building2,
  Settings,
  LogOut,
  Lock,
} from "lucide-react";
import { WorkspaceApi, type SessionInfo } from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface WorkspaceShellProps {
  session: SessionInfo;
  onSessionCleared: () => void;
}

const NAV_ITEMS = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard },
  { to: "/invoices", label: "Outward Registers", icon: FileSpreadsheet },
  { to: "/customers", label: "Customer Master", icon: Users },
  { to: "/credit-notes", label: "Credit Notes", icon: FileMinus },
  { to: "/debit-notes", label: "Customer Debit Notes", icon: FilePlus },
  { to: "/parts", label: "Part Search", icon: Search },
  { to: "/import", label: "Import Wizard", icon: UploadCloud },
  { to: "/reports", label: "Reports & Tally", icon: BarChart3 },
  { to: "/audits", label: "GST & CA Audits", icon: ShieldAlert },
  { to: "/company", label: "Company Profile", icon: Building2 },
  { to: "/maintenance", label: "Backups & Security", icon: Settings },
];

export function WorkspaceShell({ session, onSessionCleared }: WorkspaceShellProps) {
  const location = useLocation();

  const handleLogout = async () => {
    await WorkspaceApi.logout();
    onSessionCleared();
  };

  const handleLock = async () => {
    await WorkspaceApi.lockWorkspace();
    onSessionCleared();
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex">
      <aside className="w-64 border-r border-slate-800 bg-slate-900/60 flex flex-col justify-between p-4">
        <div className="space-y-6">
          <div>
            <div className="text-sm font-bold text-amber-400">Sales Monitoring Next</div>
            <div className="text-xs font-mono text-slate-400 mt-1">
              {session.company_code} • v{session.schema_version}
            </div>
          </div>

          <nav className="space-y-1">
            {NAV_ITEMS.map((item) => {
              const Icon = item.icon;
              const active = location.pathname === item.to;
              return (
                <Link
                  key={item.to}
                  to={item.to}
                  className={cn(
                    "flex items-center justify-between px-3 py-2 rounded-lg text-xs font-medium transition-colors",
                    active
                      ? "bg-amber-600/20 text-amber-300 border border-amber-500/30"
                      : "text-slate-300 hover:bg-slate-800/80"
                  )}
                >
                  <span className="flex items-center gap-2.5">
                    <Icon className="w-4 h-4" />
                    {item.label}
                  </span>
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="space-y-3 border-t border-slate-800 pt-4">
          <div className="text-xs">
            <div className="font-semibold text-slate-200">{session.display_name}</div>
            <div className="text-[11px] text-slate-400 font-mono">
              @{session.username} • {session.role}
            </div>
          </div>
          <div className="flex gap-2">
            <Button size="sm" variant="secondary" className="flex-1" onClick={() => void handleLogout()}>
              <LogOut className="w-3.5 h-3.5" /> Sign Out
            </Button>
            <Button size="sm" variant="outline" onClick={() => void handleLock()} title="Lock SQLCipher Workspace">
              <Lock className="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>
      </aside>

      <main className="flex-1 p-6 overflow-y-auto">
        <Outlet />
      </main>
    </div>
  );
}
