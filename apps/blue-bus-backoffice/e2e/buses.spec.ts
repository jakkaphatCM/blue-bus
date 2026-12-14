import { expect, test, type Locator } from "@playwright/test";
import { ACCOUNTS, deleteBus, login } from "./helpers";

// Feature 17: an Admin adds a bus, renames it, changes its layout while it has
// no trips, retires and restores it, then deletes it. The plate is unique per
// run; afterAll deletes the bus through the API if the test stopped early.
/** The radio is visually hidden, so choose a layout the way a user does: through its label. */
function layoutCard(dialog: Locator, testId: string): Locator {
  return dialog.locator("label").filter({ has: dialog.page().getByTestId(testId) });
}

test.describe("bus management", () => {
  const plate = `E2E-${String(Date.now())}`;
  let busId: string | null = null;

  test.afterAll(async () => {
    if (busId) await deleteBus(busId);
  });

  test("an admin manages a bus", async ({ page }) => {
    await login(page, ACCOUNTS.admin);

    // 1. Create a 2-1 x 8 bus; the preview counts 24 seats.
    await page.goto("/admin/buses");
    await page.getByTestId("bus-create-open").click();
    const form = page.getByTestId("bus-form-dialog");
    await form.getByTestId("bus-form-plate").fill(plate);
    await layoutCard(form, "bus-form-layout-2-1").click();
    await form.getByTestId("bus-form-row-count").click();
    await form.getByTestId("bus-form-row-count-option-8").click();
    await expect(form.getByTestId("bus-form-capacity")).toContainText(/\b24\b/);
    await form.getByTestId("bus-form-submit").click();
    await expect(page).toHaveURL(/\/admin\/buses\/[^/?]+$/);
    busId = new URL(page.url()).pathname.split("/").pop() ?? null;
    await expect(page.getByTestId("bus-page")).toContainText(plate);
    await expect(page.getByTestId("bus-layout-value")).toContainText(/\b24\b/);

    // 2. Rename the plate.
    const renamed = `${plate}-B`;
    await page.getByTestId("bus-edit-info").click();
    const edit = page.getByTestId("bus-form-dialog");
    await edit.getByTestId("bus-form-plate").fill(renamed);
    await edit.getByTestId("bus-form-submit").click();
    await expect(edit).toBeHidden();
    await expect(page.getByTestId("bus-page")).toContainText(renamed);

    // 3. Change the layout to 2-2 x 5: 20 seats.
    await page.getByTestId("bus-edit-layout").click();
    const layout = page.getByTestId("bus-layout-dialog");
    await layoutCard(layout, "bus-layout-layout-2-2").click();
    await layout.getByTestId("bus-layout-row-count").click();
    await layout.getByTestId("bus-layout-row-count-option-5").click();
    await layout.getByTestId("bus-layout-submit").click();
    await expect(layout).toBeHidden();
    await expect(page.getByTestId("bus-layout-value")).toContainText(/\b20\b/);

    // 4. Deactivate, find it in the inactive tab, activate again.
    await page.getByTestId("bus-deactivate").click();
    await page.getByTestId("bus-deactivate-confirm").click();
    await expect(page.getByTestId("bus-status")).toHaveText("ปิดใช้งาน");
    await page.goto(`/admin/buses?status=inactive&q=${encodeURIComponent(renamed)}`);
    await expect(page.getByTestId("bus-row")).toHaveCount(1);
    await page.getByTestId("bus-row").click();
    await page.getByTestId("bus-activate").click();
    await page.getByTestId("bus-activate-confirm").click();
    await expect(page.getByTestId("bus-status")).toHaveText("เปิดใช้งาน");

    // 5. Delete; the list no longer has it.
    await page.getByTestId("bus-delete").click();
    await page.getByTestId("bus-delete-confirm").click();
    await expect(page).toHaveURL(/\/admin\/buses$/);
    busId = null;
    await page.goto(`/admin/buses?q=${encodeURIComponent(plate)}`);
    // bus-empty and the "0 รายการ" summary render only once the list response has loaded.
    await expect(page.getByTestId("bus-result-count")).toHaveText("0 รายการ");
    await expect(page.getByTestId("bus-empty")).toBeVisible();
    await expect(page.getByTestId("bus-row")).toHaveCount(0);
  });
});
