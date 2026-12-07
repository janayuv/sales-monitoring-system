import { useEffect, useState } from "react";
import { HashRouter, Navigate, Route, Routes } from "react-router";
import { Toaster } from "sonner";
import { WorkspaceApi, type SessionInfo } from "@/lib/ipc";
import { WorkspaceAuthPage } from "@/pages/WorkspaceAuthPage";
import { WorkspaceShell } from "@/pages/WorkspaceShell";
import { MaintenanceBackupsPage } from "@/pages/MaintenanceBackupsPage";
import { CompanyProfilePage } from "@/pages/CompanyProfilePage";
import { CustomerMasterPage } from "@/pages/CustomerMasterPage";
import { PartSearchPage } from "@/pages/PartSearchPage";
import { ImportWizardPage } from "@/pages/ImportWizardPage";
import { OutwardRegistersPage } from "@/pages/OutwardRegistersPage";
import { CreditNotesPage } from "@/pages/CreditNotesPage";
import { CustomerDebitNotesPage } from "@/pages/CustomerDebitNotesPage";
import { DashboardPage } from "@/pages/DashboardPage";
import { ReportsExportsPage } from "@/pages/ReportsExportsPage";
import { ComplianceAuditsPage } from "@/pages/ComplianceAuditsPage";

export function App() {
  const [session, setSession] = useState<SessionInfo | null>(null);
  const [booting, setBooting] = useState(true);

  useEffect(() => {
    WorkspaceApi.currentSession()
      .then((s) => setSession(s?.authenticated ? s : null))
      .catch(() => setSession(null))
      .finally(() => setBooting(false));
  }, []);

  if (booting) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center text-sm text-slate-400">
        Initializing Sales Monitoring System Next...
      </div>
    );
  }

  return (
    <>
      <Toaster position="top-right" richColors theme="dark" />
      {!session ? (
        <WorkspaceAuthPage onAuthenticated={setSession} />
      ) : (
        <HashRouter>
          <Routes>
            <Route element={<WorkspaceShell session={session} onSessionCleared={() => setSession(null)} />}>
              <Route path="/" element={<DashboardPage />} />
              <Route path="/invoices" element={<OutwardRegistersPage />} />
              <Route path="/customers" element={<CustomerMasterPage />} />
              <Route path="/credit-notes" element={<CreditNotesPage />} />
              <Route path="/debit-notes" element={<CustomerDebitNotesPage />} />
              <Route path="/parts" element={<PartSearchPage />} />
              <Route path="/import" element={<ImportWizardPage />} />
              <Route path="/reports" element={<ReportsExportsPage />} />
              <Route path="/audits" element={<ComplianceAuditsPage />} />
              <Route path="/company" element={<CompanyProfilePage />} />
              <Route path="/maintenance" element={<MaintenanceBackupsPage />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Route>
          </Routes>
        </HashRouter>
      )}
    </>
  );
}

export default App;
