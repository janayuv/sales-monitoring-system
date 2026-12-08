import { render, screen, act } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect, vi, afterEach } from "vitest";
import { ToastProvider, useToast } from "../ToastContext";

function DemoConsumer() {
  const toast = useToast();
  return (
    <div>
      <button onClick={() => toast.success("Backup created")}>Trigger Success</button>
      <button onClick={() => toast.error("Connection failed")}>Trigger Error</button>
    </div>
  );
}

describe("ToastContext", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("displays success and error notifications and dismisses on close click", async () => {
    const user = userEvent.setup();
    render(
      <ToastProvider>
        <DemoConsumer />
      </ToastProvider>,
    );

    await user.click(screen.getByRole("button", { name: "Trigger Success" }));
    expect(screen.getByText("Backup created")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Trigger Error" }));
    expect(screen.getByText("Connection failed")).toBeInTheDocument();

    const closeButtons = screen.getAllByRole("button", { name: /Dismiss notification/i });
    await user.click(closeButtons[0]);
    expect(screen.queryByText("Backup created")).not.toBeInTheDocument();
    expect(screen.getByText("Connection failed")).toBeInTheDocument();
  });

  it("auto-dismisses notifications after duration", () => {
    vi.useFakeTimers();
    render(
      <ToastProvider defaultDurationMs={3000}>
        <DemoConsumer />
      </ToastProvider>,
    );

    act(() => {
      screen.getByRole("button", { name: "Trigger Success" }).click();
    });
    expect(screen.getByText("Backup created")).toBeInTheDocument();

    act(() => {
      vi.advanceTimersByTime(3100);
    });
    expect(screen.queryByText("Backup created")).not.toBeInTheDocument();
  });
});
