import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { WorkspaceAuthPage } from "@/pages/WorkspaceAuthPage";
import { WorkspaceApi } from "@/lib/ipc";

vi.mock("@/lib/ipc", () => ({
  WorkspaceApi: {
    listWorkspaces: vi.fn(),
    openWorkspace: vi.fn(),
    setupInitialAdmin: vi.fn(),
    login: vi.fn(),
  },
}));

describe("WorkspaceAuthPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(WorkspaceApi.listWorkspaces).mockResolvedValue([
      {
        company_code: "ACME",
        file_name: "company_ACME.db",
        size_bytes: 4096,
        modified_at: "2026-12-07T00:00:00Z",
        has_saved_key: true,
      },
    ]);
  });

  it("renders discovered workspaces and transitions to login stage after unlocking SQLCipher", async () => {
    const user = userEvent.setup();
    vi.mocked(WorkspaceApi.openWorkspace).mockResolvedValue({
      company_code: "ACME",
      database_path: "C:\\AppData\\company_ACME.db",
      schema_version: 1,
      cipher_version: "4.4.2 community",
      journal_mode: "WAL",
      needs_setup: false,
    });
    vi.mocked(WorkspaceApi.login).mockResolvedValue({
      authenticated: true,
      user_id: 1,
      username: "admin",
      display_name: "Plant Admin",
      role: "Admin",
      company_code: "ACME",
      database_path: "C:\\AppData\\company_ACME.db",
      schema_version: 1,
    });

    const onAuthenticated = vi.fn();
    render(<WorkspaceAuthPage onAuthenticated={onAuthenticated} />);

    const chip = await screen.findByText(/ACME/);
    await user.click(chip);
    await user.click(screen.getByRole("button", { name: /unlock encrypted database/i }));

    await waitFor(() => {
      expect(screen.getByText(/Sign In to ACME/i)).toBeInTheDocument();
    });

    await user.type(screen.getByLabelText(/^Username$/i), "admin");
    await user.type(screen.getByLabelText(/^Password$/i), "StrongPassword#2026");
    await user.click(screen.getByRole("button", { name: /sign in/i }));

    await waitFor(() => {
      expect(onAuthenticated).toHaveBeenCalledWith(
        expect.objectContaining({
          authenticated: true,
          company_code: "ACME",
          role: "Admin",
        })
      );
    });
  });

  it("blocks invalid company code with Zod validation before calling backend", async () => {
    const user = userEvent.setup();
    render(<WorkspaceAuthPage onAuthenticated={vi.fn()} />);

    await user.type(screen.getByLabelText(/company code/i), "!");
    await user.click(screen.getByRole("button", { name: /unlock encrypted database/i }));

    await waitFor(() => {
      expect(screen.getByText(/company code must be at least 2 characters/i)).toBeInTheDocument();
    });
    expect(WorkspaceApi.openWorkspace).not.toHaveBeenCalled();
  });
});
