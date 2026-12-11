import { expect, test } from "@playwright/test";
import { ACCOUNTS, createPaidSeededBooking, login } from "./helpers";

test("an admin finds a paid booking, cancels it with a note, and sees it cancelled", async ({
  page,
}) => {
  const { reference } = await createPaidSeededBooking(ACCOUNTS.booker, "6A");
  await login(page, ACCOUNTS.admin);

  // The list renders a table (md and up) and cards (below md) and hides one
  // with CSS, so pick the visible link.
  const rowLink = () =>
    page.getByTestId("booking-link").filter({ hasText: reference }).locator("visible=true");

  await page.goto("/admin/bookings");
  await page.getByTestId("booking-search").fill(reference);
  await expect(page).toHaveURL(/q=/);
  await expect(page.getByTestId("booking-link")).toHaveCount(2);
  await rowLink().click();
  await expect(page).toHaveURL(/\/admin\/bookings\/[^/?]+$/);
  await expect(page.getByTestId("booking-page")).toBeVisible();
  await expect(page.getByTestId("booking-payment-card")).toContainText("สำเร็จ");

  await page.getByTestId("booking-cancel").click();
  await page.getByTestId("cancel-booking-note").fill("ลูกค้าโทรขอยกเลิก");
  await page.getByTestId("cancel-booking-confirm").click();

  await expect(page.getByTestId("booking-status")).toHaveText("ยกเลิกแล้ว");
  await expect(page.getByTestId("booking-cancelled-notice")).toContainText(
    "ยกเลิกการจองแล้ว คืนเงิน ฿",
  );
  await expect(page.getByTestId("booking-timeline")).toContainText("Admin ยกเลิกการจอง");

  await page.goto(`/admin/bookings?status=cancelled&q=${reference}`);
  await expect(rowLink()).toBeVisible();
});
