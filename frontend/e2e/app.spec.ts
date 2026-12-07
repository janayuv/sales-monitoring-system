import { expect, test } from "@playwright/test";

test("renders workspace unlock auth gate cleanly without console errors or localStorage secrets", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));

  await page.goto("/");
  await expect(page.getByText("Sales Monitoring System Next")).toBeVisible();
  await expect(page.getByText(/Unlock or Create Encrypted Workspace/i)).toBeVisible();

  const lsLen = await page.evaluate(() => window.localStorage.length);
  expect(lsLen).toBe(0);
  expect(errors).toEqual([]);
});
