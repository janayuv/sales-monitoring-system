import React from "react";
import { AlertTriangle, RotateCcw } from "lucide-react";

interface ErrorBoundaryProps {
  children: React.ReactNode;
}

interface ErrorBoundaryState {
  hasError: boolean;
  errorMessage: string;
}

export class ErrorBoundary extends React.Component<ErrorBoundaryProps, ErrorBoundaryState> {
  constructor(props: ErrorBoundaryProps) {
    super(props);
    this.state = { hasError: false, errorMessage: "" };
  }

  static getDerivedStateFromError(error: unknown): ErrorBoundaryState {
    const message = error instanceof Error ? error.message : String(error);
    return { hasError: true, errorMessage: message || "Unexpected application error" };
  }

  componentDidCatch(error: unknown, info: React.ErrorInfo): void {
    console.error("Unhandled UI render error:", error, info.componentStack);
  }

  private handleReset = (): void => {
    this.setState({ hasError: false, errorMessage: "" });
  };

  render(): React.ReactNode {
    if (this.state.hasError) {
      return (
        <div
          role="alert"
          className="min-h-screen flex items-center justify-center bg-[var(--ember-bg,#0f172a)] text-[var(--ember-text-primary,#f8fafc)] p-6"
        >
          <div className="max-w-md w-full rounded-2xl border border-rose-500/40 bg-[var(--ember-surface,#1e293b)] p-6 shadow-xl space-y-4">
            <div className="flex items-center gap-3 text-rose-400">
              <AlertTriangle className="w-6 h-6 shrink-0" />
              <h1 className="text-lg font-bold font-serif">Something went wrong</h1>
            </div>
            <p className="text-xs text-[var(--ember-text-secondary,#cbd5e1)] leading-relaxed">
              An unexpected error occurred while rendering this view. Your database remains safe.
            </p>
            <pre className="text-[11px] font-mono bg-black/25 border border-white/10 rounded-lg p-3 overflow-x-auto text-rose-300">
              {this.state.errorMessage}
            </pre>
            <div className="flex items-center gap-2 pt-2">
              <button
                type="button"
                onClick={this.handleReset}
                className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer"
              >
                <RotateCcw className="w-3.5 h-3.5" />
                Try Again
              </button>
              <button
                type="button"
                onClick={() => window.location.reload()}
                className="px-4 py-2 rounded-lg border border-white/15 hover:bg-white/10 text-xs font-semibold cursor-pointer"
              >
                Reload Window
              </button>
            </div>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}
