import { expect, test, type Page } from "@playwright/test";
import { ACCOUNTS, deleteCatalogue, login } from "./helpers";

/** Opens the seeded หมอชิต 2 station from the station search and returns its id. */
async function openMoChit2(page: Page): Promise<string> {
  await page.goto(`/admin/stations?q=${encodeURIComponent("หมอชิต 2")}`);
  const row = page.getByTestId("station-row");
  await expect(row).toHaveCount(1);
  await row.click();
  await expect(page).toHaveURL(/\/admin\/stations\/[^/?]+$/);
  await expect(page.getByTestId("station-page")).toBeVisible();
  return new URL(page.url()).pathname.split("/").pop() ?? "";
}

// Features 18 and 19: an Admin adds a station, links it to the network with a
// route and its return, and retires the new route; a route the timetable still
// uses cannot be retired. The station name is unique per run, because stations
// outlive global setup; afterAll deletes the routes and the station it made.
test.describe("station and route management", () => {
  const created: { routeIds: string[]; stationId: string | null } = {
    routeIds: [],
    stationId: null,
  };

  test.beforeEach(async ({ page }) => {
    await login(page, ACCOUNTS.admin);
  });

  test.afterAll(async () => {
    await deleteCatalogue(created);
  });

  test("an admin creates a station, a route with its return, and deactivates the new route", async ({
    page,
  }) => {
    const name = `สถานีทดสอบ ${String(Date.now())}`;
    const mochitId = await openMoChit2(page);

    await page.goto("/admin/stations");
    await page.getByTestId("station-create-open").click();
    const stationDialog = page.getByTestId("station-form-dialog");
    await stationDialog.getByTestId("station-name-th").fill(name);
    await stationDialog.getByTestId("station-province").fill("ชลบุรี");
    await stationDialog.getByTestId("station-province").press("Enter");
    await expect(stationDialog.getByTestId("station-province")).toHaveValue("ชลบุรี");
    await stationDialog.getByTestId("station-address").fill("ถนนสุขุมวิท อำเภอเมืองชลบุรี");
    await stationDialog.getByTestId("station-form-submit").click();
    await expect(page).toHaveURL(/\/admin\/stations\/[^/?]+$/);
    await expect(page.getByTestId("station-page")).toContainText(name);
    const stationId = new URL(page.url()).pathname.split("/").pop() ?? "";
    created.stationId = stationId;

    await page.goto("/admin/routes");
    await page.getByTestId("route-create-open").click();
    const routeDialog = page.getByTestId("route-create-dialog");
    await routeDialog.getByTestId("route-origin").click();
    await routeDialog.getByTestId(`route-origin-option-${stationId}`).click();
    await routeDialog.getByTestId("route-destination").click();
    await routeDialog.getByTestId(`route-destination-option-${mochitId}`).click();
    await expect(routeDialog.getByTestId("route-create-reverse")).toBeChecked();
    await routeDialog.getByTestId("route-create-submit").click();
    await expect(page).toHaveURL(/\/admin\/routes\/[^/?]+$/);
    const routeUrl = page.url();
    created.routeIds.push(new URL(routeUrl).pathname.split("/").pop() ?? "");
    await expect(page.getByTestId("route-reverse-link")).toBeVisible();
    const reverseHref = await page.getByTestId("route-reverse-link").getAttribute("href");
    created.routeIds.push(reverseHref?.split("/").pop() ?? "");

    await page.goto(`/admin/routes?q=${encodeURIComponent(name)}`);
    const rows = page.getByTestId("route-row");
    await expect(rows).toHaveCount(2);
    for (const row of await rows.all()) {
      await expect(row).toContainText("มี");
      await expect(row).not.toContainText("ไม่มี");
    }

    await page.goto(routeUrl);
    await page.getByTestId("route-deactivate").click();
    await page.getByTestId("route-deactivate-confirm").click();
    await expect(page.getByTestId("route-status")).toHaveText("ปิดใช้งาน");
    await expect(page.getByTestId("route-activate")).toBeVisible();
  });

  test("a route with active timetable slots cannot be deactivated", async ({ page }) => {
    await openMoChit2(page);
    // The seed gives หมอชิต 2 more than 8 routes, so the list starts collapsed.
    const routesCard = page.getByTestId("station-routes-card");
    await routesCard.getByRole("button", { name: /^แสดงทั้งหมด/ }).click();
    await expect(routesCard.getByRole("button", { name: "แสดงน้อยลง" })).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    await page
      .getByTestId("station-route")
      .filter({ hasText: /หมอชิต 2\s*→\s*เชียงใหม่ \(อาเขต\)/ })
      .click();
    await expect(page).toHaveURL(/\/admin\/routes\/[^/?]+$/);

    const card = page.getByTestId("route-status-card");
    await expect(card.getByTestId("route-deactivate-blocked")).toBeVisible();
    await expect(card.getByTestId("route-blocking-schedules")).toContainText(/\d{2}:\d{2} · /);
    await expect(card.getByTestId("route-deactivate")).toBeDisabled();
  });
});
