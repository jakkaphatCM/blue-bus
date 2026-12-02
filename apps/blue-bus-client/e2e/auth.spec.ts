import { expect, test } from "@playwright/test";
import {
  ACCOUNTS,
  WRONG_PASSWORD,
  latestResetLink,
  login,
  requestPasswordReset,
  submitLogin,
} from "./helpers";

// Registering creates the account and signs the visitor in straight away (D18).
test.describe("registration", () => {
  test("a visitor registers and lands on the home page signed in", async ({ page }) => {
    const account = ACCOUNTS.newCustomer;
    await page.goto("/register");
    await page.getByTestId("register-name").fill(account.name);
    await page.getByTestId("register-email").fill(account.email);
    await page.getByTestId("register-password").fill(account.password);
    await page.getByTestId("register-submit").click();

    const firstName = account.name.split(" ")[0] ?? account.name;
    await expect(page.getByTestId("user-menu-name")).toHaveText(firstName);
    await expect(page).toHaveURL("/");
  });
});

// One email belongs to one account; a second registration is refused.
test.describe("duplicate registration", () => {
  test("registering an existing email shows the email-taken error", async ({ page }) => {
    const account = ACCOUNTS.customer;
    await page.goto("/register");
    await page.getByTestId("register-name").fill(account.name);
    await page.getByTestId("register-email").fill(account.email);
    await page.getByTestId("register-password").fill(account.password);
    await page.getByTestId("register-submit").click();

    await expect(page.getByTestId("form-error")).toHaveAttribute("data-error-code", "EMAIL_TAKEN");
  });
});

// A failed sign-in never says whether the email or the password was wrong.
test.describe("wrong password", () => {
  test("a wrong password shows the generic error", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, { email: ACCOUNTS.customer.email, password: WRONG_PASSWORD });

    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "INVALID_CREDENTIALS",
    );
  });
});

// The customer app accepts customers only; staff use the backoffice (D13).
test.describe("app role", () => {
  test("a staff account cannot sign in to the customer app", async ({ page }) => {
    await page.goto("/login");
    await submitLogin(page, ACCOUNTS.staff);

    // Same code as a wrong password: no role enumeration.
    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "INVALID_CREDENTIALS",
    );
    await expect(page).toHaveURL("/login");
  });
});

// Signing out ends the session, so protected pages ask to sign in again.
test.describe("logout", () => {
  test("after logout the account page redirects to login", async ({ page }) => {
    await login(page, ACCOUNTS.customer);
    await page.getByTestId("user-menu-name").click();
    await page.getByTestId("logout-button").click();
    await expect(page.getByTestId("user-menu-name")).toHaveCount(0);

    await page.goto("/account");

    await expect(page).toHaveURL("/login?callbackUrl=%2Faccount");
  });
});

// Signing in from a protected page continues to that page (D12).
test.describe("callback after sign-in", () => {
  test("a visitor sent to login from a protected page returns there after signing in", async ({
    page,
  }) => {
    await page.goto("/account");
    await expect(page).toHaveURL("/login?callbackUrl=%2Faccount");

    await submitLogin(page, ACCOUNTS.customer);

    await expect(page.getByTestId("account-page")).toBeVisible();
  });
});

// A forgotten password is replaced through the emailed one-time link (D18).
test.describe("password reset", () => {
  test("a customer resets the password through the emailed link and signs in with the new one", async ({
    page,
  }) => {
    const account = ACCOUNTS.resetCustomer;
    await requestPasswordReset(page, account.email);
    await page.goto(await latestResetLink(account.email));
    await page.getByTestId("reset-password").fill(account.newPassword);
    await page.getByTestId("reset-submit").click();
    await expect(page.getByTestId("reset-success")).toBeVisible();

    await submitLogin(page, { email: account.email, password: account.newPassword });

    await expect(page.getByTestId("user-menu-name")).toBeVisible();
  });
});

// Resetting revokes every API session, so a signed-in customer is signed
// out too instead of landing home with a dead session (D18).
test.describe("password reset while signed in", () => {
  test("a signed-in customer who resets the password is signed out and sees the notice", async ({
    page,
  }) => {
    const account = ACCOUNTS.signedInResetCustomer;
    await login(page, account);
    await requestPasswordReset(page, account.email);
    await page.goto(await latestResetLink(account.email));
    await page.getByTestId("reset-password").fill(account.newPassword);
    await page.getByTestId("reset-submit").click();

    await expect(page.getByTestId("reset-success")).toBeVisible();
    await expect(page).toHaveURL("/login?reset=1");
    await expect(page.getByTestId("user-menu-name")).toHaveCount(0);
  });
});

// A reset link works once; replaying it is refused (Review Focus 3).
test.describe("reset link reuse", () => {
  test("a used reset link is refused", async ({ page }) => {
    const account = ACCOUNTS.usedLinkCustomer;
    await requestPasswordReset(page, account.email);
    const link = await latestResetLink(account.email);
    await page.goto(link);
    await page.getByTestId("reset-password").fill(account.newPassword);
    await page.getByTestId("reset-submit").click();
    await expect(page.getByTestId("reset-success")).toBeVisible();

    await page.goto(link);
    await page.getByTestId("reset-password").fill(account.password);
    await page.getByTestId("reset-submit").click();

    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "RESET_TOKEN_INVALID",
    );
  });
});
