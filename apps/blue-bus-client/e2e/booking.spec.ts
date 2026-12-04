import { expect, test } from "@playwright/test";
import { ACCOUNTS, login, openSeatMap } from "./helpers";

// Held seats become a pending booking once the passengers are filled in.
test.describe("booking", () => {
  test("a customer books two held seats and sees the pending booking", async ({ page }) => {
    await login(page, ACCOUNTS.bookingCustomer);
    await openSeatMap(page, { cardIndex: 1 });
    await page.getByTestId("seat-5A").click();
    await page.getByTestId("seat-5B").click();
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
    const review = page.getByTestId("checkout-review-step");
    await expect(review).toContainText("•••• 4521");
    await expect(review).toContainText("•••• 4567");
    await page.getByTestId("checkout-confirm").click();

    await expect(page).toHaveURL(/\/bookings\/[^/]+$/);
    await expect(page.getByTestId("booking-reference")).toHaveText(/^[A-HJ-KM-NP-Z2-9]{6}$/);
    await expect(page.getByTestId("booking-status")).toHaveText("รอชำระเงิน");
    await expect(page.getByTestId("booking-pay")).toHaveAttribute("href", /\/pay$/);

    const bookingUrl = page.url();

    // Confirm replaces /booking in the history, so Back lands on /hold, whose
    // redirect must return to the pending booking.
    await page.goBack();
    await expect(page).toHaveURL(bookingUrl);

    // /booking itself must also redirect, not show an empty form to resubmit.
    await page.goto("/booking");
    await expect(page).toHaveURL(bookingUrl);
    await expect(page.getByTestId("checkout-page")).toHaveCount(0);
  });
});
