import { expect, test, type Locator, type Page } from "@playwright/test";
import path from "node:path";
import { ACCOUNTS, deleteBus, login } from "./helpers";

// Bus images: an Admin adds an image (real MinIO), turns the customer switch on,
// survives a failed upload with a retry, replaces and removes images. afterAll
// deletes the bus through the API.
const FIXTURE = path.join(import.meta.dirname, "fixtures", "bus.png");
const STORAGE_PUT = "http://localhost:9000/**";

function layoutCard(dialog: Locator, testId: string): Locator {
  return dialog.locator("label").filter({ has: dialog.page().getByTestId(testId) });
}

async function expectLoaded(img: Locator) {
  await expect
    .poll(() => img.evaluate((el: HTMLImageElement) => el.naturalWidth), { timeout: 20_000 })
    .toBeGreaterThan(0);
}

async function addImage(page: Page) {
  await page.getByTestId("bus-image-input").setInputFiles(FIXTURE);
}

test.describe("bus images", () => {
  const plate = `E2E-IMG-${String(Date.now())}`;
  let busId: string | null = null;
  const consoleErrors: string[] = [];

  test.afterAll(async () => {
    if (busId) await deleteBus(busId);
  });

  test("an admin manages a bus's images", async ({ page }) => {
    page.on("console", (message) => {
      if (message.type() === "error") consoleErrors.push(message.text());
    });
    await login(page, ACCOUNTS.admin);

    // 1. Create a bus and open its detail page.
    await page.goto("/admin/buses");
    await page.getByTestId("bus-create-open").click();
    const form = page.getByTestId("bus-form-dialog");
    await form.getByTestId("bus-form-plate").fill(plate);
    await layoutCard(form, "bus-form-layout-2-1").click();
    await form.getByTestId("bus-form-row-count").click();
    await form.getByTestId("bus-form-row-count-option-8").click();
    await form.getByTestId("bus-form-submit").click();
    await expect(page).toHaveURL(/\/admin\/buses\/[^/?]+$/);
    busId = new URL(page.url()).pathname.split("/").pop() ?? null;

    const card = page.getByTestId("bus-images-card");
    const tiles = card.getByTestId("bus-image");
    const count = card.getByTestId("bus-images-count");
    await expect(card).toBeVisible();
    await expect(tiles).toHaveCount(0);

    // 2. Add one image through the hidden input; it loads from the real storage.
    await addImage(page);
    await expect(tiles).toHaveCount(1);
    await expectLoaded(tiles.first().locator("img"));
    await expect(count).toContainText("1");

    // 3. The customer switch survives a reload.
    const toggle = card.getByRole("switch", { name: "แสดงรูปให้ลูกค้าเห็น" });
    await expect(toggle).toHaveAttribute("aria-checked", "false");
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-checked", "true");
    await page.reload();
    await expect(
      page.getByTestId("bus-images-card").getByRole("switch", { name: "แสดงรูปให้ลูกค้าเห็น" }),
    ).toHaveAttribute("aria-checked", "true");

    // 4. The next storage PUT fails once; ลองใหม่ succeeds.
    let failed = false;
    await page.route(STORAGE_PUT, async (route) => {
      if (route.request().method() === "PUT" && !failed) {
        failed = true;
        await route.fulfill({
          status: 500,
          headers: { "access-control-allow-origin": "*" },
          body: "boom",
        });
        return;
      }
      await route.fallback();
    });
    await addImage(page);
    await expect(card.getByText("อัปโหลดไม่สำเร็จ")).toBeVisible();
    expect(failed).toBe(true);
    await card.getByTestId("bus-image-retry").click();
    await expect(tiles).toHaveCount(2);
    await expect(card.getByTestId("bus-image-pending")).toHaveCount(0);
    await expect(count).toContainText("2");
    await expectLoaded(tiles.nth(1).locator("img"));

    // 5. Replace image 1: new URL, same count.
    const before = await tiles.first().locator("img").getAttribute("src");
    await tiles.first().getByRole("button", { name: "เปลี่ยนรูปที่ 1" }).click();
    await addImage(page);
    await expect(tiles.first().locator("img")).not.toHaveAttribute("src", before ?? "");
    await expect(tiles).toHaveCount(2);
    await expect(card.getByTestId("bus-image-pending")).toHaveCount(0);
    await expectLoaded(tiles.first().locator("img"));
    await expect(count).toContainText("2");

    // 6. Remove image 1 through the dialog; the other becomes รูปที่ 1.
    const second = await tiles.nth(1).locator("img").getAttribute("src");
    await tiles.first().getByRole("button", { name: "ลบรูปที่ 1" }).click();
    await page.getByRole("button", { name: "ลบรูป", exact: true }).click();
    await expect(tiles).toHaveCount(1);
    await expect(count).toContainText("1");
    await expect(tiles.first().locator("img")).toHaveAttribute("src", second ?? "");
    await expect(tiles.first().locator("img")).toHaveAttribute("alt", "รูปที่ 1");

    expect(consoleErrors.filter((text) => /unsafe header/i.test(text))).toEqual([]);
  });
});
