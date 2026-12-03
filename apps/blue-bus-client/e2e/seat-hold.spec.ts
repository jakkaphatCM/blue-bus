import { expect, test } from "@playwright/test";
import { ACCOUNTS, login, openSeatMap } from "./helpers";

// Seat changes made by one customer reach another customer's open seat map live.
test.describe("live seat map", () => {
  test("a seat another customer holds leaves my selection within two seconds", async ({
    browser,
  }) => {
    const mine = await browser.newContext();
    const theirs = await browser.newContext();
    const me = await mine.newPage();
    const rival = await theirs.newPage();

    await login(me, ACCOUNTS.customer);
    await openSeatMap(me, { pax: 1, cardIndex: 0 });
    await me.getByTestId("seat-1A").click();
    await expect(me.getByTestId("seat-1A")).toHaveAttribute("data-status", "selected");

    await login(rival, ACCOUNTS.rivalCustomer);
    await openSeatMap(rival, { pax: 2, cardIndex: 0 });
    await rival.getByTestId("seat-1A").click();
    await rival.getByTestId("seat-1B").click();
    await rival.getByTestId("seat-continue").click();
    await expect(rival).toHaveURL("/hold");

    await expect(me.getByTestId("seat-1A")).toHaveAttribute("data-status", "held", {
      timeout: 2_000,
    });
    await expect(me.getByTestId("seat-conflict-alert")).toBeVisible();

    await mine.close();
    await theirs.close();
  });
});

// A held seat set is shown with a server-based countdown and can be released.
test.describe("hold page", () => {
  test("a customer holds two seats, sees the countdown and cancels the hold", async ({ page }) => {
    await login(page, ACCOUNTS.customer);
    await openSeatMap(page, { pax: 2, cardIndex: 1 });
    await page.getByTestId("seat-2A").click();
    await page.getByTestId("seat-2B").click();
    await page.getByTestId("seat-continue").click();

    await expect(page.getByTestId("hold-timer")).toHaveText(/^(09|10):\d\d$/);

    await page.getByTestId("hold-cancel").click();
    await expect(page).toHaveURL("/");
    await expect(page.getByTestId("hold-resume-banner")).toHaveCount(0);
  });
});
