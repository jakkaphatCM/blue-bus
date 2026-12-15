import { expect, test, type Page } from "@playwright/test";
import { login, openSeatMap } from "./helpers";

// Each test registers its own customer, so nothing here touches seeded accounts.
let counter = 0;

function freshAccount(label: string) {
  counter += 1;
  return {
    name: "Pailin Profile",
    email: `profile.${label}.${String(Date.now())}.${String(counter)}@e2e.bluebus.local`,
    password: "profile-pass-123",
  };
}

async function register(page: Page, account: ReturnType<typeof freshAccount>) {
  await page.goto("/register");
  await page.getByTestId("register-name").fill(account.name);
  await page.getByTestId("register-email").fill(account.email);
  await page.getByTestId("register-password").fill(account.password);
  await page.getByTestId("register-submit").click();
  await expect(page.getByTestId("user-menu-name")).toBeVisible();
}

async function saveProfile(page: Page) {
  await page.getByTestId("profile-save").click();
  await expect(page.getByRole("status").filter({ hasText: "✓" })).toBeVisible();
}

test.describe("account page", () => {
  test("a customer edits the profile and the phone prefills the checkout", async ({ page }) => {
    await register(page, freshAccount("edit"));
    await page.goto("/account");
    await expect(page.locator("#profile-name")).toBeVisible();

    // Name: the header shows the new first name without a reload.
    await page.locator("#profile-name").fill("Mali Newname");
    await saveProfile(page);
    await expect(page.getByTestId("user-menu-name")).toHaveText("Mali");

    // Phone: the saved value comes back normalised.
    await page.locator("#profile-phone").fill("081-234 5678");
    await saveProfile(page);
    await expect(page.locator("#profile-phone")).toHaveValue("0812345678");

    // The checkout starts with the profile phone (station names are Thai here).
    await openSeatMap(page, { cardIndex: 2, dayOffset: 2 });
    await page.getByTestId("seat-1B").click();
    await page.getByTestId("seat-continue").click();
    await expect(page).toHaveURL("/hold");
    await page.getByTestId("hold-continue").click();
    await expect(page).toHaveURL("/booking");
    await expect(page.locator("#checkout-phone")).toHaveValue("0812345678");

    // Language: English applies at once and survives a reload.
    await page.goto("/account");
    await page.getByTestId("profile-language-en").check({ force: true });
    await saveProfile(page);
    await expect(page.getByRole("heading", { level: 1, name: "My account" })).toBeVisible();
    await page.reload();
    await expect(page.getByRole("heading", { level: 1, name: "My account" })).toBeVisible();
  });

  test("a saved language is applied at the next sign-in on a fresh browser", async ({
    page,
    browser,
  }) => {
    const account = freshAccount("lang");
    await register(page, account);
    await page.goto("/account");
    await page.getByTestId("profile-language-en").check({ force: true });
    await saveProfile(page);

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

  test("changing the password keeps this device signed in and signs the other out", async ({
    page,
    browser,
  }) => {
    const account = freshAccount("password");
    await register(page, account);

    const second = await browser.newContext();
    try {
      const other = await second.newPage();
      await login(other, account);
      await other.goto("/account");
      await expect(other.locator("#profile-name")).toBeVisible();

      await page.goto("/account");
      await page.locator("#password-current").fill(account.password);
      await page.locator("#password-new").fill("profile-new-pass-456");
      await page.getByTestId("password-submit").click();
      await expect(page.getByRole("status").filter({ hasText: "✓" })).toBeVisible();

      // This device stays signed in and can still save.
      await expect(page).toHaveURL(/\/account$/);
      await page.locator("#profile-name").fill("Still Signedin");
      await saveProfile(page);
      await expect(page).toHaveURL(/\/account$/);

      // The other device's next signed-in page leads to login.
      await other.goto("/account");
      await expect(other).toHaveURL(/\/login/);
    } finally {
      await second.close();
    }
  });
});
