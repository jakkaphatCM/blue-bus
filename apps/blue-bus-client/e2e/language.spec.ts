import { expect, test, type Page } from "@playwright/test";
import { login, openSeatMap } from "./helpers";

// A fresh customer registers on the Thai page, so the account language starts as "th".
async function register(page: Page, account: { name: string; email: string; password: string }) {
  await page.goto("/register");
  await page.getByTestId("register-name").fill(account.name);
  await page.getByTestId("register-email").fill(account.email);
  await page.getByTestId("register-password").fill(account.password);
  await page.getByTestId("register-submit").click();
  await expect(page.getByTestId("user-menu-name")).toBeVisible();
}

function seconds(text: string | null): number {
  const match = /^(\d\d):(\d\d)$/.exec(text?.trim() ?? "");
  if (!match) throw new Error(`not a countdown: ${String(text)}`);
  return Number(match[1]) * 60 + Number(match[2]);
}

test.describe("language switch", () => {
  test("switching to English mid-booking keeps the form, the countdown and the url", async ({
    page,
    context,
    browser,
  }) => {
    const account = {
      name: "Lalita Language",
      email: `language.${String(Date.now())}@e2e.bluebus.local`,
      password: "language-pass-123",
    };
    await register(page, account);

    await openSeatMap(page, { cardIndex: 2, dayOffset: 2 });
    await page.getByTestId("seat-3C").click();
    await page.getByTestId("seat-continue").click();
    await expect(page).toHaveURL("/hold");
    await page.getByTestId("hold-continue").click();
    await expect(page).toHaveURL("/booking");

    // Thai page: the heading is Thai and the account has not chosen English.
    await expect(page.getByRole("heading", { level: 1, name: "ข้อมูลผู้โดยสาร" })).toBeVisible();
    await page.locator("#checkout-name-0").fill("สมหญิง ใจงาม");
    await page.locator("#checkout-phone").fill("081-234-5678");

    const timer = page.getByRole("timer").first();
    await expect(timer).not.toHaveText("10:00");
    const before = seconds(await timer.textContent());
    const urlBefore = page.url();

    const saved = page.waitForResponse(
      (response) =>
        response.url().endsWith("/api/v1/auth/me/language") &&
        response.request().method() === "PUT",
    );
    await page.getByRole("button", { name: "เปลี่ยนภาษา" }).click();
    await page.getByRole("menuitemradio", { name: "English" }).click();
    expect((await saved).ok()).toBe(true);

    await expect(page.getByRole("heading", { level: 1, name: "Passenger details" })).toBeVisible();
    await expect(page.locator("#checkout-name-0")).toHaveValue("สมหญิง ใจงาม");
    await expect(page.locator("#checkout-phone")).toHaveValue("081-234-5678");
    expect(page.url()).toBe(urlBefore);
    const after = seconds(await timer.textContent());
    expect(after).toBeLessThanOrEqual(before);
    expect(after).toBeGreaterThan(0);

    // The account saved "en": a fresh sign-in on a clean browser opens in English.
    await context.clearCookies();
    const fresh = await browser.newContext();
    try {
      const other = await fresh.newPage();
      await login(other, account);
      await other.goto("/account");
      await expect(other.getByRole("heading", { level: 1, name: "My account" })).toBeVisible();
    } finally {
      await fresh.close();
    }
  });
});
