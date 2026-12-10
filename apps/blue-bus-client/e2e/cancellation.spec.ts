import { expect, test, type Page } from "@playwright/test";
import { ACCOUNTS, login, openSeatMap } from "./helpers";

/** Holds `seat` on the trip, books it for one passenger and lands on the pending order's pay page. */
async function bookOneSeat(
  page: Page,
  seat: string,
  trip: { cardIndex: number; dayOffset?: number },
) {
  await openSeatMap(page, trip);
  await page.getByTestId(`seat-${seat}`).click();
  await page.getByTestId("seat-continue").click();
  await expect(page).toHaveURL("/hold");
  await page.getByTestId("hold-continue").click();
  await expect(page).toHaveURL("/booking");
  await page.locator("#checkout-name-0").fill("สมชาย ใจดี");
  await page.locator("#checkout-idnumber-0").fill("1-1037-01234-52-1");
  await page.locator("#checkout-phone").fill("081-234-5678");
  await page.getByTestId("checkout-review").click();
  await page.getByTestId("checkout-confirm").click();
  await expect(page).toHaveURL(/\/orders\/[^/]+\/pay$/);
}

test.describe("cancellation", () => {
  test("a customer cancels an unpaid booking and finds it muted in history", async ({ page }) => {
    await login(page, ACCOUNTS.cancelCustomer);
    await bookOneSeat(page, "4A", { cardIndex: 1 });
    const reference = (await page.getByTestId("pay-reference").innerText()).trim();

    await page.getByTestId("order-cancel").click();
    await page.getByTestId("order-cancel-confirm").click();
    // The cancelled order is no longer payable: the pay page moves to the order page.
    await expect(page).toHaveURL(/\/orders\/[^/]+$/);
    await expect(page.getByTestId("order-cancelled-alert")).toContainText("คุณยกเลิกคำสั่งซื้อนี้แล้ว");

    await page.goto("/bookings?tab=history");
    const card = page.getByTestId("booking-summary").filter({ hasText: reference });
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute("data-status", "cancelled");
  });

  test("a customer requests cancellation of a paid booking, then withdraws the request", async ({
    page,
  }) => {
    await login(page, ACCOUNTS.requestCustomer);
    // Two days ahead is always more than 24h before departure.
    await bookOneSeat(page, "4B", { cardIndex: 1, dayOffset: 2 });
    const reference = (await page.getByTestId("pay-reference").innerText()).trim();

    await page.getByTestId("pay-outcome-success").click();
    await page.getByTestId("pay-submit").click();
    await expect(page).toHaveURL(/\/orders\/[^/]+$/, { timeout: 15_000 });
    await expect(page.getByTestId("order-paid-alert")).toBeVisible({ timeout: 15_000 });
    await page.getByTestId("order-booking").getByTestId("order-booking-view").click();
    await expect(page).toHaveURL(/\/bookings\/[^/]+$/);
    const bookingUrl = page.url();
    await expect(page.getByTestId("booking-status")).toHaveText("ยืนยันแล้ว");

    await page.getByTestId("cancellation-open").click();
    await page.getByTestId("cancellation-reason-change_of_plans").click();
    await page.getByTestId("cancellation-request-submit").click();
    await expect(page.getByTestId("cancellation-pending-banner")).toContainText(
      "รอเจ้าหน้าที่ตรวจคำขอยกเลิก",
    );

    await page.goto("/bookings");
    const card = page.getByTestId("booking-summary").filter({ hasText: reference });
    await expect(card.getByTestId("booking-summary-request-pending")).toBeVisible();

    await page.goto(bookingUrl);
    await page.getByTestId("cancellation-withdraw").click();
    await expect(page.getByTestId("cancellation-card")).toHaveAttribute("data-view", "request");
    await expect(page.getByTestId("cancellation-pending-banner")).toHaveCount(0);
  });
});
