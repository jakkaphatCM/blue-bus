import { expect, test, type Page } from "@playwright/test";
import { ACCOUNTS, createPendingCancellationRequest, login } from "./helpers";

// The queue renders both a table (md and up) and cards (below md) and hides
// one with CSS. The Desktop Chrome project is wide, so the table row is the
// visible one.
function queueRow(page: Page, reference: string) {
  return page.getByTestId("cancellation-row").filter({ hasText: reference });
}

/** Opens the pending queue and the review page of the request on `reference`. */
async function openReview(page: Page, reference: string) {
  await page.goto("/admin/cancellations");
  await queueRow(page, reference).getByRole("link", { name: reference }).click();
  await expect(page).toHaveURL(/\/admin\/cancellations\/[^/?]+$/);
  await expect(page.getByTestId("cancellation-review")).toBeVisible();
}

// The two tests share one pending queue: they run in order so the approve
// test can expect the queue to be empty afterwards.
test.describe.configure({ mode: "default" });

test.describe("cancellation requests", () => {
  test("an admin approves a request and finds it decided as approved", async ({ page }) => {
    const { reference } = await createPendingCancellationRequest(ACCOUNTS.requester, "5A");
    await login(page, ACCOUNTS.admin);

    await openReview(page, reference);
    await page.getByTestId("review-approve").click();
    await page.getByTestId("approve-confirm").click();
    await expect(page.getByTestId("review-approve")).toHaveCount(0);

    await page.goto("/admin/cancellations");
    await expect(page.getByTestId("cancellation-empty")).toBeVisible();

    await page.getByTestId("cancellation-tab-decided").click();
    await expect(queueRow(page, reference)).toContainText("อนุมัติ");
  });

  test("an admin rejects a request with a note and finds it decided as rejected", async ({
    page,
  }) => {
    const { reference } = await createPendingCancellationRequest(ACCOUNTS.requester, "5B");
    await login(page, ACCOUNTS.admin);

    await openReview(page, reference);
    await page.getByTestId("review-reject").click();
    await page.getByTestId("reject-confirm").click();
    await expect(page.getByTestId("field-error-note")).toHaveText("กรุณาระบุเหตุผล");

    await page.getByTestId("reject-note").fill("ขอยกเลิกและจองใหม่ซ้ำหลายครั้ง");
    await page.getByTestId("reject-confirm").click();
    await expect(page.getByTestId("review-reject")).toHaveCount(0);

    await page.goto("/admin/cancellations?tab=decided");
    await expect(queueRow(page, reference)).toContainText("ปฏิเสธ");
  });
});
