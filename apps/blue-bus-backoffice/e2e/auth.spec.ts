import { expect, test } from "@playwright/test";
import { BACKOFFICE_URL } from "./env";
import { ACCOUNTS, latestResetLink, login, requestPasswordReset, submitLogin } from "./helpers";

// Signing in sends each backoffice role to its own home (D14).
test.describe("role landing", () => {
  test("an admin signs in and lands on the admin home", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, ACCOUNTS.admin);

    await expect(page.getByTestId("dashboard-page")).toBeVisible();
    await expect(page).toHaveURL("/admin");
  });

  test("a staff member signs in and lands on the staff home", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, ACCOUNTS.staff);

    await expect(page.getByTestId("staff-home")).toBeVisible();
    await expect(page).toHaveURL("/staff");
  });
});

// Each role's area refuses the other role and sends it home (AUTH-06).
test.describe("area guard", () => {
  test("a staff member opening the admin area is sent to the staff home", async ({ page }) => {
    await login(page, ACCOUNTS.staff);

    await page.goto("/admin");

    await expect(page.getByTestId("staff-home")).toBeVisible();
    await expect(page).toHaveURL("/staff");
  });

  test("an admin opening the staff area is sent to the admin home", async ({ page }) => {
    await login(page, ACCOUNTS.admin);

    await page.goto("/staff");

    await expect(page.getByTestId("dashboard-page")).toBeVisible();
    await expect(page).toHaveURL("/admin");
  });
});

// The backoffice accepts admin and staff only, with the same generic error as
// a wrong password: no role enumeration (D13).
test.describe("app role", () => {
  test("a customer account cannot sign in to the backoffice", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, ACCOUNTS.customer);

    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "INVALID_CREDENTIALS",
    );
    await expect(page).toHaveURL("/login");
  });
});

// A deactivated account is refused even with the right password (D23).
test.describe("deactivated account", () => {
  test("a deactivated staff account sees the account-disabled error", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, ACCOUNTS.inactiveStaff);

    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "ACCOUNT_DISABLED",
    );
    await expect(page).toHaveURL("/login");
  });
});

// The menu lists only the modules the role may use (AUTH-06).
test.describe("navigation", () => {
  test("the admin navigation does not show staff modules", async ({ page }) => {
    await login(page, ACCOUNTS.admin);

    await expect(page.getByTestId("nav-item-AdminArea")).toBeVisible();
    // StaffArea has a page today, so only the CASL rules keep it out of the
    // admin menu. CheckIn has no page yet (href null); this starts guarding
    // the rules once its page ships.
    await expect(page.getByTestId("nav-item-StaffArea")).toHaveCount(0);
    await expect(page.getByTestId("nav-item-CheckIn")).toHaveCount(0);
  });
});

// A staff reset link opens the backoffice, and the new password works there
// (D9, D18).
test.describe("password reset", () => {
  test("a staff member resets the password through a backoffice link", async ({ page }) => {
    const account = ACCOUNTS.resetStaff;
    await requestPasswordReset(page, account.email);
    const link = new URL(await latestResetLink(account.email));
    expect(`${link.origin}${link.pathname}`).toBe(`${BACKOFFICE_URL}/reset-password`);

    await page.goto(link.href);
    await page.getByTestId("reset-password").fill(account.newPassword);
    await page.getByTestId("reset-submit").click();
    await expect(page.getByTestId("reset-success")).toBeVisible();
    await expect(page).toHaveURL("/login?reset=1");

    await submitLogin(page, { email: account.email, password: account.newPassword });

    await expect(page.getByTestId("staff-home")).toBeVisible();
  });
});

// Signing out ends the session, so the areas ask to sign in again (AUTH-03).
test.describe("logout", () => {
  test("after logout the admin area redirects to login", async ({ page }) => {
    await login(page, ACCOUNTS.admin);
    await page.getByTestId("logout-button").click();
    await expect(page.getByTestId("login-submit")).toBeVisible();

    await page.goto("/admin");

    await expect(page).toHaveURL("/login?callbackUrl=%2Fadmin");
  });
});
