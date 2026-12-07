import { expect, test } from "@playwright/test";
import { ACCOUNTS, login } from "./helpers";

// One walk through feature 22: preset, home station and trip assignment.
// Everything the test adds it removes again.
test("an admin changes a preset, a home station and a trip assignment of a staff member", async ({
  page,
}) => {
  await login(page, ACCOUNTS.admin);

  // The list renders a table and cards; the table is the visible one at desktop width.
  await page.goto("/admin/staff");
  await page
    .getByTestId("staff-table")
    .getByRole("link", { name: ACCOUNTS.staff.name, exact: true })
    .click();
  await expect(page).toHaveURL(/\/admin\/staff\/[^/?]+$/);
  await expect(page.getByTestId("staff-page")).toBeVisible();

  // Preset: Supervisor, then back to Checker.
  const save = page.getByTestId("preset-save");
  await page.getByTestId("preset-supervisor").check();
  await save.click();
  await expect(page.getByTestId("preset-saved")).toBeVisible();
  await page.getByTestId("preset-checker").check();
  await expect(page.getByTestId("preset-saved")).toHaveCount(0);
  await save.click();
  await expect(page.getByTestId("preset-saved")).toBeVisible();

  // Home station: tick the first available one and save, then remove it.
  await page.getByTestId("home-stations-edit").click();
  await page
    .getByTestId("station-picker-row")
    .filter({ has: page.getByRole("checkbox", { checked: false }) })
    .first()
    .click();
  await expect(page.getByTestId("station-picker-summary")).toContainText("1");
  await page.getByTestId("station-picker-save").click();
  await expect(page.getByTestId("edit-stations-dialog")).toBeHidden();
  const chip = page.getByTestId("home-station-chip");
  await expect(chip).toHaveCount(1);
  await chip.getByRole("button").click();
  await page.getByTestId("remove-station-dialog-confirm").click();
  await expect(chip).toHaveCount(0);

  // Trip: assign the first assignable row for today, find it, remove it.
  await page.getByTestId("trips-add").click();
  const assign = page.getByTestId("trip-picker-assign").first();
  await expect(assign).toBeVisible();
  await assign.click();
  await page.getByTestId("trip-picker-done").click();
  const trip = page.getByTestId("staff-trip");
  await expect(trip).toHaveCount(1);
  await page.getByTestId("trip-remove").click();
  await page.getByTestId("remove-trip-dialog-confirm").click();
  await expect(trip).toHaveCount(0);
});
