import { expect, test, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  bangkokDateKey,
  login,
  pickDate,
  pickReturnDate,
  pickStation,
  SEED_ROUTE,
} from "./helpers";

/** Clicks the first `count` seats that are available on the visible map. */
async function pickSeats(page: Page, count: number) {
  await expect(page.getByTestId("seat-map")).toBeVisible();
  const available = page.locator('[data-testid^="seat-"][data-status="available"]');
  await expect(available.last()).toBeVisible();
  for (let i = 0; i < count; i++) {
    // From the back of the bus: other specs take the front seats of these trips.
    // Each click turns a seat "selected", so the last available one moves on.
    await available.last().click();
  }
  await expect(page.locator('[data-testid^="seat-"][data-status="selected"]')).toHaveCount(count);
}

// A round trip: search both ways, pick a return, pick seats on both legs, hold.
test.describe("round trip", () => {
  test("a customer books both legs up to checkout", async ({ page }) => {
    await login(page, ACCOUNTS.roundTripCustomer);
    await page.goto("/");
    // The label's tap-target overlay covers the radio itself, so click the label.
    await page
      .locator("label")
      .filter({ has: page.getByTestId("trip-type-round") })
      .click();
    await expect(page.getByTestId("trip-type-round")).toBeChecked();
    await pickStation(page, "from", SEED_ROUTE.from);
    await pickStation(page, "to", SEED_ROUTE.to);
    await pickDate(page, bangkokDateKey(1));
    await pickReturnDate(page, bangkokDateKey(2), bangkokDateKey(1));
    await page.getByTestId("search-submit").click();

    await expect(page.getByTestId("round-trip-steps")).toBeVisible();
    await page.getByTestId("trip-card").first().click();
    await expect(page).toHaveURL(/out=/);

    await page.locator('[data-testid="return-card"][data-state="selectable"]').first().click();
    await page.getByTestId("round-trip-continue").click();

    await expect(page.getByTestId("leg-tab-0")).toHaveAttribute("aria-selected", "true");
    await pickSeats(page, 2);
    await page.getByTestId("seat-next-leg").click();
    await expect(page.getByTestId("leg-tab-1")).toHaveAttribute("aria-selected", "true");
    await pickSeats(page, 2);
    await page.getByTestId("seat-continue").click();

    await expect(page).toHaveURL("/hold");
    await expect(page.getByTestId("hold-timer")).toHaveText(/^(09|10):\d\d$/);
    await expect(
      page
        .getByText(/หมอชิต 2.*→.*อาเขต/)
        .filter({ visible: true })
        .first(),
    ).toBeVisible();
    await expect(
      page
        .getByText(/อาเขต.*→.*หมอชิต 2/)
        .filter({ visible: true })
        .first(),
    ).toBeVisible();

    await page.getByTestId("hold-continue").click();
    await expect(page).toHaveURL("/booking");
    const summary = page.getByTestId("checkout-page");
    await expect(summary).toContainText(/หมอชิต 2.*→.*อาเขต/);
    await expect(summary).toContainText(/อาเขต.*→.*หมอชิต 2/);
  });
});
