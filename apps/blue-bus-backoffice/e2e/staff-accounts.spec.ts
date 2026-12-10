import { expect, test, type Browser } from "@playwright/test";
import { ACCOUNTS, login, submitLogin } from "./helpers";

// One walk through feature 22 account management: create, first sign-in,
// password reset, deactivate and activate. The email is unique per run; global
// setup's user deletion cleans it up.
test("an admin creates a staff account, resets its password, deactivates and activates it", async ({
  page,
  browser,
}) => {
  const email = `staff-acct-${String(Date.now())}@e2e-bo.bluebus.local`;
  await login(page, ACCOUNTS.admin);

  // Create with the generated password.
  await page.goto("/admin/staff");
  await page.getByTestId("staff-create-open").click();
  const dialog = page.getByTestId("create-staff-dialog");
  await dialog.getByTestId("create-staff-name").fill("Acct Staff");
  await dialog.getByTestId("create-staff-email").fill(email);
  const created = await dialog.getByTestId("create-staff-password").inputValue();
  expect(created).toMatch(/^\S{4}-\S{4}-\S{4}$/);
  await dialog.getByTestId("create-staff-submit").click();

  // The new staff page shows the password once; a reload does not.
  await expect(page).toHaveURL(/\/admin\/staff\/[^/?]+$/);
  await expect(page.getByTestId("one-time-password")).toHaveText(created);
  await page.reload();
  await expect(page.getByTestId("staff-page")).toBeVisible();
  await expect(page.getByTestId("one-time-password")).toHaveCount(0);

  // The staff member signs in in a second context.
  const staffContext = await newContext(browser);
  const staff = await staffContext.newPage();
  await staff.goto("/login");
  await submitLogin(staff, { email, password: created });
  await expect(staff).toHaveURL("/staff");
  await expect(staff.getByTestId("staff-home")).toBeVisible();

  // Reset: the staff session ends and only the new password works.
  await page.getByTestId("account-reset-password").click();
  const reset = page.getByTestId("set-password-dialog");
  const next = await reset.getByTestId("set-password").inputValue();
  expect(next).not.toBe(created);
  await reset.getByTestId("set-password-submit").click();
  await expect(page.getByTestId("one-time-password-panel-reset")).toBeVisible();
  await expect(page.getByTestId("one-time-password")).toHaveText(next);

  await staff.goto("/staff");
  await expect(staff).toHaveURL(/\/login/);
  await staff.goto("/login");
  await submitLogin(staff, { email, password: created });
  await expect(staff.getByTestId("form-error")).toHaveAttribute(
    "data-error-code",
    "INVALID_CREDENTIALS",
  );
  await submitLogin(staff, { email, password: next });
  await expect(staff).toHaveURL("/staff");
  await staff.context().clearCookies();

  // Deactivate: the staff login is refused.
  await page.getByTestId("account-deactivate").click();
  await page.getByTestId("deactivate-confirm").click();
  await expect(page.getByTestId("staff-inactive-notice")).toBeVisible();
  await staff.goto("/login");
  await submitLogin(staff, { email, password: next });
  await expect(staff.getByTestId("form-error")).toHaveAttribute(
    "data-error-code",
    "ACCOUNT_DISABLED",
  );

  // Activate: the latest password works again.
  await page.getByTestId("account-activate").click();
  await page.getByTestId("activate-confirm").click();
  await expect(page.getByTestId("staff-inactive-notice")).toHaveCount(0);
  await staff.goto("/login");
  await submitLogin(staff, { email, password: next });
  await expect(staff).toHaveURL("/staff");

  await staffContext.close();
});

async function newContext(browser: Browser) {
  return browser.newContext({ baseURL: test.info().project.use.baseURL });
}
