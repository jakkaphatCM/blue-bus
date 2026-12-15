import { expect, test } from "@playwright/test";
import { ACCOUNTS, login, submitLogin } from "./helpers";

// Feature 02: the profile page is reached from the shell header, edits the
// account, and a password change keeps this device signed in. The staff
// account is its own, so the password change cannot break other specs.
test.describe("profile", () => {
  test("a staff member edits the profile and changes the password", async ({ page }) => {
    const account = ACCOUNTS.profileStaff;
    await login(page, account);

    await page.getByTestId("user-name").click();
    await expect(page).toHaveURL("/staff/profile");

    await page.getByTestId("profile-name").fill("Pimchai Renamed");
    await page.getByTestId("profile-language-en").check({ force: true });
    await page.getByTestId("profile-save").click();
    await expect(page.getByTestId("user-name")).toHaveText("Pimchai Renamed");
    await expect(
      page.getByRole("heading", { level: 1, name: "Profile", exact: true }),
    ).toBeVisible();

    await page.getByTestId("password-current").fill(account.password);
    await page.getByTestId("password-new").fill(account.newPassword);
    await page.getByTestId("password-submit").click();
    await expect(page.getByText("Password changed")).toBeVisible();
    await expect(page).toHaveURL("/staff/profile");

    // This device is still signed in: another save works.
    await page.getByTestId("profile-name").fill("Pimchai Again");
    await page.getByTestId("profile-save").click();
    await expect(page.getByTestId("user-name")).toHaveText("Pimchai Again");

    await page.getByTestId("logout-button").click();
    await expect(page).toHaveURL(/\/login/);

    await page.goto("/login");
    await submitLogin(page, account);
    await expect(page.getByTestId("form-error")).toHaveAttribute(
      "data-error-code",
      "INVALID_CREDENTIALS",
    );

    // The profile save wrote the locale cookie and it survives logout; clear
    // it so the sign-in alone (events.signIn) has to set the stored language.
    await page.context().clearCookies();
    await page.goto("/login");
    await submitLogin(page, { email: account.email, password: account.newPassword });
    await expect(page.getByTestId("user-name")).toBeVisible();
    await page.goto("/staff/profile");
    await expect(
      page.getByRole("heading", { level: 1, name: "Profile", exact: true }),
    ).toBeVisible();
  });

  test("an admin opens the profile from the header", async ({ page }) => {
    await login(page, ACCOUNTS.admin);

    await page.getByTestId("user-name").click();

    await expect(page).toHaveURL("/admin/profile");
    await expect(page.getByTestId("profile-save")).toBeVisible();
  });
});
