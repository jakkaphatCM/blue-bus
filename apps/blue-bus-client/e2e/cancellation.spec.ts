import { expect, test, type Page } from "@playwright/test";
import { ACCOUNTS, login, openSeatMap } from "./helpers";

/** Holds `seat` on the trip, books it for one passenger and lands on the pending booking page. */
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
  await expect(page).toHaveURL(/\/bookings\/[^/]+$/);
  await expect(page.getByTestId("booking-status")).toHaveText("รอชำระเงิน");
}

test.describe("cancellation", () => {
  test("a customer cancels an unpaid booking and finds it muted in history", async ({ page }) => {
    await login(page, ACCOUNTS.cancelCustomer);
    await bookOneSeat(page, "4A", { cardIndex: 1 });
    const reference = (await page.getByTestId("booking-reference").innerText()).trim();

    await page.getByTestId("cancel-booking-open").click();
    await page.getByTestId("cancel-booking-confirm").click();
    await expect(page.getByTestId("cancelled-banner")).toContainText("คุณยกเลิกการจองนี้แล้ว");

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
    const bookingUrl = page.url();
    const reference = (await page.getByTestId("booking-reference").innerText()).trim();

    await page.getByTestId("booking-pay").click();
    await expect(page).toHaveURL(/\/bookings\/[^/]+\/pay$/);
    await page.getByTestId("pay-outcome-success").click();
    await page.getByTestId("pay-submit").click();
    await expect(page.getByTestId("booking-status")).toHaveText("ยืนยันแล้ว", { timeout: 15_000 });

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
