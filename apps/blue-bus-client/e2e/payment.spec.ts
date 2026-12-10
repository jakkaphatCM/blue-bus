import { expect, test } from "@playwright/test";
import { ACCOUNTS, login, openSeatMap } from "./helpers";

// The simulated gateway answers through a callback the API's worker delivers
// about a second later (PAYMENT_CALLBACK_DELAY in e2e/env.ts) plus its poll.
test.describe("payment", () => {
  test("a customer pays a booking and sees it confirmed with its tickets", async ({ page }) => {
    await login(page, ACCOUNTS.payingCustomer);
    await openSeatMap(page, { cardIndex: 2 });
    await page.getByTestId("seat-3A").click();
    await page.getByTestId("seat-3B").click();
    await page.getByTestId("seat-continue").click();
    await expect(page).toHaveURL("/hold");
    await page.getByTestId("hold-continue").click();
    await expect(page).toHaveURL("/booking");

    await page.locator("#checkout-name-0").fill("สมชาย ใจดี");
    await page.locator("#checkout-idnumber-0").fill("1-1037-01234-52-1");
    await page.locator("#checkout-name-1").fill("Jane Doe");
    await page.getByTestId("checkout-idtype-1-passport").click();
    await page.locator("#checkout-idnumber-1").fill("aa1234567");
    await page.locator("#checkout-phone").fill("081-234-5678");
    await page.getByTestId("checkout-review").click();
    await page.getByTestId("checkout-confirm").click();

    await expect(page).toHaveURL(/\/orders\/[^/]+\/pay$/);
    await page.getByTestId("pay-outcome-success").click();
    await page.getByTestId("pay-submit").click();

    // Waiting for the callback, then the order page with its one booking.
    await expect(page).toHaveURL(/\/orders\/[^/]+$/, { timeout: 15_000 });
    await expect(page.getByTestId("order-paid-alert")).toBeVisible({ timeout: 15_000 });
    const orderBooking = page.getByTestId("order-booking");
    await expect(orderBooking).toHaveCount(1);
    await orderBooking.getByTestId("order-booking-view").click();

    await expect(page).toHaveURL(/\/bookings\/[^/]+$/);
    await expect(page.getByTestId("booking-status")).toHaveText("ยืนยันแล้ว");
    await expect(page.getByTestId("booking-confirmed-alert")).toBeVisible();
    await expect(page.getByTestId("ticket")).toHaveCount(2);

    // The e-ticket page: QR, counter, first seat, then the PDF download.
    const reference = (await page.getByTestId("booking-reference").innerText()).trim();
    const bookingId = /\/bookings\/([^/]+)$/.exec(page.url())?.[1] ?? "";
    expect(bookingId).not.toBe("");
    await page.getByTestId("view-ticket").click();
    await expect(page).toHaveURL(/\/bookings\/[^/]+\/tickets$/);
    await expect(page.getByRole("img", { name: /คิวอาร์โค้ดของตั๋ว ที่นั่ง 3[AB]/ }).first()).toBeVisible();
    await expect(page.getByTestId("ticket-counter")).toHaveText("1 / 2");
    await expect(page.getByTestId("ticket-seat").first()).toContainText(/3[AB]/);

    // The page renders a mobile and a desktop download button; one is hidden by CSS.
    const [download] = await Promise.all([
      page.waitForEvent("download"),
      page.locator('[data-testid="tickets-download"]:visible').click(),
    ]);
    expect(download.suggestedFilename()).toBe(`bluebus-${reference}.pdf`);

    // My bookings: other specs may leave bookings on the account, so only this
    // reference is asserted, never totals or empty states.
    await page.getByTestId("user-menu-name").click();
    await page.getByTestId("user-menu-bookings").click();
    await expect(page).toHaveURL(/\/bookings(\?|$)/);
    const card = page.getByTestId("booking-summary").filter({ hasText: reference });
    await expect(card).toHaveCount(1);
    await expect(card).toHaveAttribute("data-status", "confirmed");
    await card.getByTestId("booking-summary-tickets").click();
    await expect(page).toHaveURL(`/bookings/${bookingId}/tickets`);

    await page.goBack();
    await page.getByTestId("bookings-tab-history").click();
    await expect(page).toHaveURL(/tab=history/);
    await expect(page.getByTestId("bookings-tab-history")).toHaveAttribute("aria-current", "page");
    // Wait until the list has settled before asserting the card is absent.
    await expect(
      page.getByTestId("booking-summary").or(page.getByTestId("bookings-empty")).first(),
    ).toBeVisible();
    await expect(page.getByTestId("booking-summary").filter({ hasText: reference })).toHaveCount(0);
  });
});
