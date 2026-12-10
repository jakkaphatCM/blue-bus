import { expect, test, type Page } from "@playwright/test";
import {
  ACCOUNTS,
  type Account,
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

/**
 * Signs in, searches both ways, picks a return, two seats on each leg, holds
 * and checks out: lands on the pending order's pay page and returns its two
 * booking references.
 */
async function checkOutRoundTrip(page: Page, account: Account): Promise<string[]> {
  await login(page, account);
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

  await page.locator("#checkout-name-0").fill("สมชาย ใจดี");
  await page.locator("#checkout-idnumber-0").fill("1-1037-01234-52-1");
  await page.locator("#checkout-name-1").fill("Jane Doe");
  await page.getByTestId("checkout-idtype-1-passport").click();
  await page.locator("#checkout-idnumber-1").fill("aa1234567");
  await page.locator("#checkout-phone").fill("081-234-5678");
  await page.getByTestId("checkout-review").click();
  await page.getByTestId("checkout-confirm").click();

  // One order, one payment, one booking per trip.
  await expect(page).toHaveURL(/\/orders\/[^/]+\/pay$/);
  await expect(page.getByTestId("pay-reference")).toHaveCount(2);
  const references = (await page.getByTestId("pay-reference").allInnerTexts()).map((r) => r.trim());
  expect(new Set(references).size).toBe(2);
  return references;
}

// A round trip: search both ways, pick a return, pick seats on both legs, hold,
// then check out and pay once; the paid order ends as two bookings. Serial:
// both tests take seats from the back of the same two trips.
test.describe("round trip", () => {
  test.describe.configure({ mode: "serial" });

  test("a customer books and pays both legs and gets two bookings", async ({ page }) => {
    const references = await checkOutRoundTrip(page, ACCOUNTS.roundTripCustomer);
    await page.getByTestId("pay-outcome-success").click();
    await page.getByTestId("pay-submit").click();

    await expect(page).toHaveURL(/\/orders\/[^/]+$/, { timeout: 15_000 });
    await expect(page.getByTestId("order-paid-alert")).toBeVisible({ timeout: 15_000 });
    const orderBookings = page.getByTestId("order-booking");
    await expect(orderBookings).toHaveCount(2);
    for (const reference of references) {
      await expect(orderBookings.filter({ hasText: reference })).toHaveCount(1);
    }

    // After payment each booking stands on its own: no leg labels in My Bookings.
    await page.goto("/bookings");
    for (const reference of references) {
      const card = page.getByTestId("booking-summary").filter({ hasText: reference });
      await expect(card).toHaveCount(1);
      await expect(card).toHaveAttribute("data-status", "confirmed");
      await expect(card).not.toContainText(/ขาไป|ขากลับ/);
    }
  });

  test("a customer cancels the unpaid round trip whole (O3)", async ({ page }) => {
    const references = await checkOutRoundTrip(page, ACCOUNTS.roundTripCancelCustomer);

    // Before payment the order is cancelled whole: one action, both bookings.
    await page.getByTestId("order-cancel").click();
    await page.getByTestId("order-cancel-confirm").click();
    await expect(page).toHaveURL(/\/orders\/[^/]+$/);
    await expect(page.getByTestId("order-cancelled-alert")).toBeVisible();
    const orderBookings = page.getByTestId("order-booking");
    await expect(orderBookings).toHaveCount(2);
    for (const reference of references) {
      await expect(orderBookings.filter({ hasText: reference })).toHaveAttribute(
        "data-status",
        "cancelled",
      );
    }

    await page.goto("/bookings?tab=history");
    for (const reference of references) {
      const card = page.getByTestId("booking-summary").filter({ hasText: reference });
      await expect(card).toHaveCount(1);
      await expect(card).toHaveAttribute("data-status", "cancelled");
    }
  });
});
