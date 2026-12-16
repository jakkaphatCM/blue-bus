import { expect, test, type Page } from "@playwright/test";
import { BACKOFFICE_URL } from "./env";
import { ACCOUNTS, submitLogin } from "./helpers";

// Feature 28: the language switcher. The account is its own, so saving the
// language cannot change what other specs see.
const switcher = (page: Page) => page.getByRole("button", { name: /เปลี่ยนภาษา|Change language/ });

async function choose(page: Page, name: "ไทย" | "English") {
  await switcher(page).locator("visible=true").first().click();
  await page.getByRole("menuitemradio", { name }).click();
}

test("the language follows the switcher, keeps the page state, and is saved to the account", async ({
  page,
  browser,
}) => {
  const account = ACCOUNTS.languageAdmin;

  await page.goto("/login");
  await choose(page, "English");
  await expect(page.getByLabel("Email")).toBeVisible();
  await expect(page.getByLabel("Password")).toBeVisible();

  await submitLogin(page, account);
  await expect(page.getByTestId("user-name")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();

  await page.goto("/admin/bookings");
  await expect(page.getByRole("heading", { level: 1, name: "Bookings" })).toBeVisible();
  await page.getByTestId("booking-search").fill("zzzz");
  await expect(page).toHaveURL(/q=zzzz/);

  await choose(page, "ไทย");
  await expect(page.getByRole("heading", { level: 1, name: "การจอง" })).toBeVisible();
  await expect(page.getByTestId("booking-search")).toHaveValue("zzzz");
  await expect(page).toHaveURL(/q=zzzz/);

  // End on English: a fresh browser with no cookie shows Thai (the default),
  // so only a language saved to the account can make the last sign-in English.
  const saved = page.waitForResponse(
    (r) => r.url().includes("/api/v1/auth/me/language") && r.request().method() === "PUT",
  );
  await choose(page, "English");
  expect((await saved).ok()).toBe(true);
  await expect(page.getByRole("heading", { level: 1, name: "Bookings" })).toBeVisible();

  await page.getByTestId("logout-button").click();
  await expect(page).toHaveURL(/\/login/);

  const fresh = await browser.newContext({ baseURL: BACKOFFICE_URL });
  const page2 = await fresh.newPage();
  await page2.goto("/login");
  await expect(page2.getByLabel("อีเมล")).toBeVisible();
  await submitLogin(page2, account);
  await expect(page2.getByTestId("user-name")).toBeVisible();
  await expect(page2.getByRole("heading", { level: 1, name: "Overview" })).toBeVisible();
  await fresh.close();
});
