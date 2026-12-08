const FORMULA_PREFIX_RE = /^[=+\-@\t\r]/;

/**
 * Formats a CSV cell safely: neutralizes spreadsheet formula prefixes
 * (`=`, `+`, `-`, `@`, `\t`, `\r`) on non-numeric strings and doubles embedded quotes.
 */
export function formatCsvCell(value: unknown): string {
  if (value === null || value === undefined) {
    return `""`;
  }
  const str = String(value);
  const safe = typeof value === "number" ? str : FORMULA_PREFIX_RE.test(str) ? `'${str}` : str;
  return `"${safe.replace(/"/g, '""')}"`;
}

const HTML_ESCAPE_MAP: Record<string, string> = {
  "&": "&amp;",
  "<": "&lt;",
  ">": "&gt;",
  '"': "&quot;",
  "'": "&#39;",
};

/**
 * Escapes HTML special characters to prevent XSS in print windows.
 */
export function escapeHtml(value: unknown): string {
  if (value === null || value === undefined) {
    return "";
  }
  return String(value).replace(/[&<>"']/g, (ch) => HTML_ESCAPE_MAP[ch] ?? ch);
}
