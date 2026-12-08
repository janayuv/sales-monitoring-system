import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import CompanyProfileForm from "../CompanyProfileForm";
import { ToastProvider } from "../../../context/ToastContext";
import { ApiService } from "../../../services/api";

vi.mock("../../../services/api", () => ({
  ApiService: {
    getCompanyProfile: vi.fn(),
    saveCompanyProfile: vi.fn(),
    readLogoAsDataUrl: vi.fn(),
  },
}));

vi.mock("@tauri-apps/plugin-dialog", () => ({
  open: vi.fn(),
}));

describe("CompanyProfileForm", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("does not query getCompanyProfile while disconnected", () => {
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});

    render(
      <ToastProvider>
        <CompanyProfileForm isConnected={false} companyCode="ICAN" />
      </ToastProvider>,
    );

    expect(ApiService.getCompanyProfile).not.toHaveBeenCalled();
    expect(errorSpy).not.toHaveBeenCalled();
    expect((screen.getByRole("button", { name: /Save Changes/i }) as HTMLButtonElement).disabled).toBe(true);

    errorSpy.mockRestore();
  });

  it("loads company profile once connected", async () => {
    (ApiService.getCompanyProfile as any).mockResolvedValue({
      id: 1n,
      company_name: "Acme Precision",
      legal_name: "Acme Precision Pvt Ltd",
      gstin: "33AAAAA0000A1Z5",
      pan: "AAAAA0000A",
      address1: "1 Main St",
      address2: null,
      location: "Chennai",
      pincode: "600001",
      state_code: "33",
      phone: null,
      email: null,
      logo: null,
    });

    const { rerender } = render(
      <ToastProvider>
        <CompanyProfileForm isConnected={false} companyCode="DEMO" />
      </ToastProvider>,
    );

    expect(ApiService.getCompanyProfile).not.toHaveBeenCalled();

    rerender(
      <ToastProvider>
        <CompanyProfileForm isConnected={true} companyCode="DEMO" />
      </ToastProvider>,
    );

    await waitFor(() => {
      expect(ApiService.getCompanyProfile).toHaveBeenCalledTimes(1);
    });
    expect((await screen.findByDisplayValue("Acme Precision")) as HTMLInputElement).toBeTruthy();
  });
});
