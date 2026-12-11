import { expect, test } from "@playwright/test";
import { ACCOUNTS, login } from "./helpers";

test("an admin sees the dashboard, switches the range and drills into the booking list", async ({
  page,
}) => {
  await login(page, ACCOUNTS.admin);
  await page.goto("/admin");

  await expect(page.getByTestId("dashboard-page")).toBeVisible();
  await expect(page.getByTestId("dashboard-count-total")).toBeVisible();
  await expect(page.getByTestId("dashboard-revenue-today")).toBeVisible();
  await expect(page.getByTestId("dashboard-checkin")).toBeVisible();
  await expect(page.getByTestId("dashboard-trip").first()).toBeVisible();

  await page.getByTestId("dashboard-range-next7").click();
  await expect(page).toHaveURL(/from=\d{4}-\d{2}-\d{2}&to=/);

  await page.getByTestId("dashboard-count-confirmed").click();
  await expect(page).toHaveURL(/\/admin\/bookings\?status=confirmed&from=\d{4}-\d{2}-\d{2}&to=/);
  await expect(page.getByTestId("bookings-page")).toBeVisible();
});
