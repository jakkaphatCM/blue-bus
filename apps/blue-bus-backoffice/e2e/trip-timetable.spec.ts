import { expect, test } from "@playwright/test";
import { ACCOUNTS, login } from "./helpers";

const bangkokDay = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Bangkok",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

// One walk through feature 20 part 1: a daily 02:00 slot generates trips, the
// trip list shows them as timetable trips, switching the slot off removes
// them, and the slot is deleted at the end. A slot left at 02:00 by an
// aborted run is deleted first.
test("an admin adds, switches off and deletes a daily timetable slot", async ({ page }) => {
  await login(page, ACCOUNTS.admin);
  await page.goto("/admin/schedules");
  await expect(page.getByTestId("schedules-page")).toBeVisible();

  // The first route (under the first province) that can take a new slot.
  const group = page
    .locator('[data-testid^="route-group-"]')
    .filter({ has: page.locator('button:not([disabled])[data-testid^="route-add-"]') })
    .first();
  await expect(group).toBeVisible();
  const province =
    (await page.getByTestId("province-detail").locator("h2").first().textContent()) ?? "";
  const schedulesUrl = `/admin/schedules?province=${encodeURIComponent(province)}`;
  const groupTestId = await group.getAttribute("data-testid");
  expect(groupTestId).toBeTruthy();
  const routeId = (groupTestId ?? "").replace("route-group-", "");

  const slots = group.locator("li[data-active]").filter({ hasText: "02:00 →" });
  while ((await slots.count()) > 0) {
    await slots.first().locator('[data-testid^="slot-delete-"]').click();
    await page.getByTestId("confirm-delete-dialog-confirm").click();
    await expect(page.getByTestId("confirm-delete-dialog")).toHaveCount(0);
  }

  // Add a daily 02:00-03:00 slot on the first free bus.
  await group.getByTestId(`route-add-${routeId}`).click();
  const dialog = page.getByTestId("slot-dialog");
  await dialog.getByTestId("slot-every-day").click();
  await dialog.locator("#slot-departure").fill("02:00");
  await dialog.locator("#slot-arrival").fill("03:00");
  await dialog.getByTestId("slot-price").fill("500");
  await dialog.getByTestId("bus-picker-trigger").click();
  const freeBus = dialog.locator('[data-testid^="bus-option-"][data-busy="false"]').first();
  await expect(freeBus).toBeVisible();
  await freeBus.click();
  await dialog.getByTestId("slot-save").click();
  await expect(dialog).toHaveCount(0);

  const sync = page.getByTestId(`sync-panel-${routeId}`);
  await expect(sync).toContainText(/สร้าง [1-9]\d* เที่ยว/);

  // Tomorrow's trip list on that route shows the generated trip.
  const tomorrow = bangkokDay.format(new Date(Date.now() + 86_400_000));
  const tripsUrl = `/admin/trips?date=${tomorrow}&routeId=${routeId}`;
  await page.goto(tripsUrl);
  await expect(page.getByTestId("trip-count")).toBeVisible();
  const row = page.getByTestId("trip-row").filter({ hasText: "02:00" });
  await expect(row).toHaveCount(1);
  await expect(row.getByTestId("trip-source")).toHaveText("ตารางเดินรถ");

  // Switch the slot off: its unbooked trips go.
  await page.goto(schedulesUrl);
  const slot = page
    .getByTestId(`route-group-${routeId}`)
    .locator("li[data-active]")
    .filter({ hasText: "02:00 →" });
  await expect(slot).toHaveCount(1);
  await slot.locator('[data-testid^="slot-toggle-"]').click();
  await page.getByTestId("confirm-disable-dialog-confirm").click();
  await expect(slot).toHaveAttribute("data-active", "false");

  await page.goto(tripsUrl);
  await expect(page.getByTestId("trip-count")).toBeVisible();
  await expect(page.getByTestId("trip-row").filter({ hasText: "02:00" })).toHaveCount(0);

  // Delete the slot.
  await page.goto(schedulesUrl);
  const left = page
    .getByTestId(`route-group-${routeId}`)
    .locator("li[data-active]")
    .filter({ hasText: "02:00 →" });
  await left.locator('[data-testid^="slot-delete-"]').click();
  await page.getByTestId("confirm-delete-dialog-confirm").click();
  await expect(left).toHaveCount(0);
});
