import { expect, test } from "@playwright/test";
import { bangkokDateKey, pickDate, pickStation, SEED_ROUTE } from "./helpers";

test.describe("search filters", () => {
  test("filters and sort live in the url, survive the seat page and clear from the no-match state", async ({
    page,
  }) => {
    // The seed runs three trips a day on this route: standard 08:00, standard 20:00, VIP 21:00.
    await page.goto("/");
    await pickStation(page, "from", SEED_ROUTE.from);
    await pickStation(page, "to", SEED_ROUTE.to);
    await pickDate(page, bangkokDateKey(1));
    await page.getByTestId("search-submit").click();
    await expect(page.getByTestId("trip-card")).toHaveCount(3);

    // Below lg the sidebar stays mounted for the sheet, so scope to the desktop sidebar.
    const sidebar = page.getByTestId("filter-sidebar");
    // The box is controlled by the url, so it flips after the click: click, then assert.
    await sidebar.getByTestId("filter-window-evening").click();
    await expect(sidebar.getByTestId("filter-window-evening")).toBeChecked();
    await expect(page.getByTestId("trip-card")).toHaveCount(1);
    await expect(page).toHaveURL(/time=evening/);
    await expect(page.getByTestId("trip-results")).toContainText("แสดง 1 จาก 3");

    // The seat page's back link returns to the same filtered list.
    await page.getByTestId("trip-card").click();
    await expect(page).toHaveURL(/\/trips\/[^/]+\/seats$/);
    await page.getByRole("link", { name: "กลับไปรายการเที่ยว" }).filter({ visible: true }).click();
    await expect(page).toHaveURL(/time=evening/);
    await expect(page.getByTestId("trip-card")).toHaveCount(1);

    await page.getByTestId("sort-select").selectOption("price-desc");
    await expect(page).toHaveURL(/sort=price-desc/);

    // Evening and VIP match nothing.
    await sidebar.getByTestId("filter-bus-vip").click();
    await expect(page.getByTestId("trip-results-no-match")).toBeVisible();

    await page.getByTestId("no-match-clear").click();
    await expect(page.getByTestId("trip-card")).toHaveCount(3);
    await expect(page.getByTestId("sort-select")).toHaveValue("price-desc");
    await expect(page).not.toHaveURL(/time=|bus=/);
  });
});
