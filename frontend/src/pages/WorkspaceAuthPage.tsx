import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Shield, Lock, KeyRound, Database, UserCheck } from "lucide-react";
import { toast } from "sonner";
import { WorkspaceApi, type SessionInfo, type WorkspaceSummary } from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const unlockSchema = z.object({
  company_code: z
    .string()
    .trim()
    .min(2, "Company code must be at least 2 characters")
    .max(24, "Company code cannot exceed 24 characters")
    .regex(/^[A-Za-z0-9_-]+$/, "Use letters, digits, '-' or '_' only"),
  db_passphrase: z.string().optional(),
  use_saved_passphrase: z.boolean(),
  remember_in_credman: z.boolean(),
});

const loginSchema = z.object({
  username: z.string().trim().min(3, "Username must be at least 3 characters"),
  password: z.string().min(8, "Password must be at least 8 characters"),
});

const setupAdminSchema = z.object({
  username: z.string().trim().min(3, "Admin username must be at least 3 characters"),
  display_name: z.string().trim().min(2, "Display name is required"),
  password: z.string().min(8, "Admin password must be at least 8 characters"),
});

type UnlockValues = z.infer<typeof unlockSchema>;
type LoginValues = z.infer<typeof loginSchema>;
type SetupAdminValues = z.infer<typeof setupAdminSchema>;

interface WorkspaceAuthPageProps {
  onAuthenticated: (session: SessionInfo) => void;
}

export function WorkspaceAuthPage({ onAuthenticated }: WorkspaceAuthPageProps) {
  const [workspaces, setWorkspaces] = useState<WorkspaceSummary[]>([]);
  const [stage, setStage] = useState<"unlock" | "setup_admin" | "login">("unlock");
  const [unlockedCompany, setUnlockedCompany] = useState<string>("");
  const [busy, setBusy] = useState(false);

  const unlockForm = useForm<UnlockValues>({
    resolver: zodResolver(unlockSchema),
    defaultValues: {
      company_code: "",
      db_passphrase: "",
      use_saved_passphrase: false,
      remember_in_credman: false,
    },
  });

  const loginForm = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { username: "", password: "" },
  });

  const setupForm = useForm<SetupAdminValues>({
    resolver: zodResolver(setupAdminSchema),
    defaultValues: { username: "admin", display_name: "Administrator", password: "" },
  });

  useEffect(() => {
    WorkspaceApi.listWorkspaces()
      .then((list) => setWorkspaces(list || []))
      .catch(() => setWorkspaces([]));
  }, []);

  const handleUnlock = async (values: UnlockValues) => {
    if (!values.use_saved_passphrase && (!values.db_passphrase || values.db_passphrase.length < 8)) {
      unlockForm.setError("db_passphrase", { message: "Database passphrase must be at least 8 characters" });
      return;
    }
    setBusy(true);
    try {
      const res = await WorkspaceApi.openWorkspace({
        company_code: values.company_code,
        db_passphrase: values.db_passphrase ?? "",
        use_saved_passphrase: values.use_saved_passphrase,
        remember_in_credman: values.remember_in_credman,
      });
      setUnlockedCompany(res.company_code);
      if (res.session?.authenticated) {
        toast.success(`Unlocked ${res.company_code} (${res.cipher_version})`);
        onAuthenticated(res.session);
        return;
      }
      setStage(res.needs_setup ? "setup_admin" : "login");
      toast.success(`Encrypted workspace ${res.company_code} unlocked (SQLCipher ${res.cipher_version})`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleSetupAdmin = async (values: SetupAdminValues) => {
    setBusy(true);
    try {
      const sess = await WorkspaceApi.setupInitialAdmin(values.username, values.display_name, values.password);
      toast.success(`Admin user '${sess.username}' created and signed in.`);
      onAuthenticated(sess);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const handleLogin = async (values: LoginValues) => {
    setBusy(true);
    try {
      const sess = await WorkspaceApi.login(values.username, values.password);
      toast.success(`Signed in as ${sess.display_name} (${sess.role})`);
      onAuthenticated(sess);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 flex items-center justify-center p-6">
      <div className="w-full max-w-lg space-y-6">
        <div className="text-center space-y-2">
          <div className="mx-auto w-12 h-12 rounded-2xl bg-amber-600/15 border border-amber-500/30 flex items-center justify-center text-amber-400">
            <Shield className="w-6 h-6" />
          </div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-100">Sales Monitoring System Next</h1>
          <p className="text-xs text-slate-400">
            SQLCipher Encrypted Workspaces • Argon2id Authentication • Windows Credential Manager
          </p>
        </div>

        {stage === "unlock" && (
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Database className="w-4 h-4 text-amber-400" />
                Unlock or Create Encrypted Workspace
              </CardTitle>
              <CardDescription>
                Keys are verified natively by SQLCipher in Go and optionally sealed in Windows Credential Manager.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {workspaces.length > 0 && (
                <div className="space-y-1.5">
                  <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                    Discovered Workspaces
                  </span>
                  <div className="flex flex-wrap gap-2">
                    {workspaces.map((w) => (
                      <button
                        key={w.company_code}
                        type="button"
                        onClick={() => {
                          unlockForm.setValue("company_code", w.company_code);
                          unlockForm.setValue("use_saved_passphrase", w.has_saved_key);
                        }}
                        className="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 border border-slate-700 text-xs font-mono text-slate-200 flex items-center gap-1.5 cursor-pointer"
                      >
                        <KeyRound className="w-3 h-3 text-amber-400" />
                        {w.company_code}
                        {w.has_saved_key && <span className="text-[10px] text-emerald-400">(Saved)</span>}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              <form onSubmit={unlockForm.handleSubmit(handleUnlock)} className="space-y-4">
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="company_code">
                    Company Code
                  </label>
                  <Input
                    id="company_code"
                    placeholder="e.g. ACME_IND"
                    className="uppercase font-mono"
                    {...unlockForm.register("company_code")}
                  />
                  {unlockForm.formState.errors.company_code && (
                    <p className="text-xs text-rose-400">{unlockForm.formState.errors.company_code.message}</p>
                  )}
                </div>

                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="db_passphrase">
                    SQLCipher Database Passphrase
                  </label>
                  <Input
                    id="db_passphrase"
                    type="password"
                    placeholder={
                      unlockForm.watch("use_saved_passphrase")
                        ? "Using key from Windows Credential Manager"
                        : "Minimum 8 characters"
                    }
                    disabled={unlockForm.watch("use_saved_passphrase")}
                    {...unlockForm.register("db_passphrase")}
                  />
                  {unlockForm.formState.errors.db_passphrase && (
                    <p className="text-xs text-rose-400">{unlockForm.formState.errors.db_passphrase.message}</p>
                  )}
                </div>

                <div className="flex flex-col gap-2 text-xs text-slate-300">
                  <label className="flex items-center gap-2 cursor-pointer">
                    <input type="checkbox" {...unlockForm.register("use_saved_passphrase")} />
                    Unlock using saved Windows Credential Manager key
                  </label>
                  <label className="flex items-center gap-2 cursor-pointer">
                    <input type="checkbox" {...unlockForm.register("remember_in_credman")} />
                    Save workspace key securely in Windows Credential Manager
                  </label>
                </div>

                <Button type="submit" disabled={busy} className="w-full">
                  <Lock className="w-4 h-4" />
                  {busy ? "Unlocking SQLCipher..." : "Unlock Encrypted Database"}
                </Button>
              </form>
            </CardContent>
          </Card>
        )}

        {stage === "setup_admin" && (
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <UserCheck className="w-4 h-4 text-emerald-400" />
                Create Initial Administrator ({unlockedCompany})
              </CardTitle>
              <CardDescription>
                First-time workspace setup. Password is hashed with Argon2id inside the encrypted database.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={setupForm.handleSubmit(handleSetupAdmin)} className="space-y-4">
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="setup_username">
                    Admin Username
                  </label>
                  <Input id="setup_username" {...setupForm.register("username")} />
                  {setupForm.formState.errors.username && (
                    <p className="text-xs text-rose-400">{setupForm.formState.errors.username.message}</p>
                  )}
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="setup_display_name">
                    Display Name
                  </label>
                  <Input id="setup_display_name" {...setupForm.register("display_name")} />
                  {setupForm.formState.errors.display_name && (
                    <p className="text-xs text-rose-400">{setupForm.formState.errors.display_name.message}</p>
                  )}
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="setup_password">
                    Password
                  </label>
                  <Input id="setup_password" type="password" {...setupForm.register("password")} />
                  {setupForm.formState.errors.password && (
                    <p className="text-xs text-rose-400">{setupForm.formState.errors.password.message}</p>
                  )}
                </div>
                <Button type="submit" disabled={busy} className="w-full">
                  {busy ? "Creating Admin..." : "Initialize Admin & Enter Workspace"}
                </Button>
              </form>
            </CardContent>
          </Card>
        )}

        {stage === "login" && (
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <UserCheck className="w-4 h-4 text-amber-400" />
                Sign In to {unlockedCompany}
              </CardTitle>
              <CardDescription>Authenticate your operator account to start a backend-authorized session.</CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={loginForm.handleSubmit(handleLogin)} className="space-y-4">
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="login_username">
                    Username
                  </label>
                  <Input id="login_username" {...loginForm.register("username")} />
                  {loginForm.formState.errors.username && (
                    <p className="text-xs text-rose-400">{loginForm.formState.errors.username.message}</p>
                  )}
                </div>
                <div className="space-y-1">
                  <label className="text-xs font-semibold text-slate-300" htmlFor="login_password">
                    Password
                  </label>
                  <Input id="login_password" type="password" {...loginForm.register("password")} />
                  {loginForm.formState.errors.password && (
                    <p className="text-xs text-rose-400">{loginForm.formState.errors.password.message}</p>
                  )}
                </div>
                <div className="flex gap-2">
                  <Button type="button" variant="secondary" onClick={() => setStage("unlock")}>
                    Switch Workspace
                  </Button>
                  <Button type="submit" disabled={busy} className="flex-1">
                    {busy ? "Verifying Argon2id..." : "Sign In"}
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}
