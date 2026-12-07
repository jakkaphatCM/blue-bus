import { expect, test } from "@playwright/test";
import { API_URL } from "./env";
import { ACCOUNTS, login } from "./helpers";

const bangkokDay = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Bangkok",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

interface Item {
  id: string;
}

async function call<T>(
  method: "GET" | "POST",
  path: string,
  token?: string,
  body?: unknown,
): Promise<{ items: T[]; item: T }> {
  const response = await fetch(`${API_URL}${path}`, {
    method,
    headers: {
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) {
    throw new Error(`${method} ${path}: HTTP ${String(response.status)} ${await response.text()}`);
  }
  return ((await response.json()) as { data: { items: T[]; item: T } }).data;
}

async function adminToken(): Promise<string> {
  const { item } = await call<{ accessToken: string }>("POST", "/api/v1/auth/login", undefined, {
    email: ACCOUNTS.admin.email,
    password: ACCOUNTS.admin.password,
    app: "backoffice",
  });
  return item.accessToken;
}

/**
 * A one-off trip (no bookings) on a bus free over `probeUntil` (default: its own arrival),
 * so a later edit inside that interval cannot clash.
 */
async function createOneOffTrip(
  token: string,
  departureAt: string,
  arrivalAt: string,
  probeUntil = arrivalAt,
): Promise<string> {
  const routes = await call<Item & { usable: boolean }>("GET", "/api/v1/admin/routes", token);
  const route = routes.items.find((r) => r.usable);
  const buses = await call<
    Item & { status: string; tripConflicts: unknown[] | null; slotConflicts: unknown[] | null }
  >(
    "GET",
    `/api/v1/admin/buses?departureAt=${encodeURIComponent(departureAt)}&arrivalAt=${encodeURIComponent(probeUntil)}`,
    token,
  );
  const bus = buses.items.find(
    (b) => b.status === "active" && !b.tripConflicts?.length && !b.slotConflicts?.length,
  );
  if (!route || !bus) throw new Error("no usable route or free bus for the one-off trip");
  const { item } = await call<Item>("POST", "/api/v1/admin/trips", token, {
    routeId: route.id,
    busId: bus.id,
    departureAt,
    arrivalAt,
    price: "500.00",
  });
  return item.id;
}

// Feature 20 part 2: the trip page, one trip with no bookings.
test("an admin runs the trip page and the staff home renders", async ({ page, browser }) => {
  const token = await adminToken();
  // Tomorrow 03:00-04:00 (Bangkok); the bus is probed over 03:00-04:30, the edited end.
  const day = bangkokDay.format(new Date(Date.now() + 86_400_000));
  const tripId = await createOneOffTrip(
    token,
    `${day}T03:00:00+07:00`,
    `${day}T04:00:00+07:00`,
    `${day}T04:30:00+07:00`,
  );
  // A second trip leaving in 4 minutes: inside the depart window, so "ออกแล้ว" is enabled at once.
  const soon = new Date(Date.now() + 4 * 60_000);
  const soonId = await createOneOffTrip(
    token,
    soon.toISOString(),
    new Date(soon.getTime() + 60 * 60_000).toISOString(),
  );

  await login(page, ACCOUNTS.admin);

  // Depart, then undo, on the trip leaving within the depart window.
  await page.goto(`/admin/trips/${soonId}`);
  await expect(page.getByTestId("trip-status").first()).toHaveAttribute("data-status", "scheduled");
  await page.getByTestId("trip-step").click();
  await expect(page.getByTestId("trip-status").first()).toHaveAttribute("data-status", "departed");
  await page.getByTestId("trip-undo").click();
  await expect(page.getByTestId("trip-status").first()).toHaveAttribute("data-status", "scheduled");
  await call("POST", `/api/v1/admin/trips/${soonId}/cancel`, token);

  // Close booking, then reopen it.
  await page.goto(`/admin/trips/${tripId}`);
  await expect(page.getByTestId("trip-status").first()).toHaveText("ตามกำหนด");
  const toggle = page.getByTestId("trip-booking-switch");
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "true");

  // Block two free seats from the seats page, then unblock one.
  await page.getByTestId("trip-seats-link").click();
  await expect(page.getByTestId("trip-seats-page")).toBeVisible();
  await page.getByTestId("seat-1A").click();
  await page.getByTestId("seat-1B").click();
  await page.getByTestId("seats-block").click();
  await expect(page.getByTestId("seat-1A")).toHaveAttribute("data-look", "blocked");
  await expect(page.getByTestId("seat-1B")).toHaveAttribute("data-look", "blocked");
  await page.goto(`/admin/trips/${tripId}`);
  await expect(page.getByTestId("trip-seats-box")).toContainText("บล็อก 2");
  await page.getByTestId("trip-seats-link").click();
  await page.getByTestId("seat-1B").click();
  await page.getByTestId("seats-unblock").click();
  await expect(page.getByTestId("seat-1B")).not.toHaveAttribute("data-look", "blocked");
  await expect(page.getByTestId("seat-1A")).toHaveAttribute("data-look", "blocked");
  await page.goto(`/admin/trips/${tripId}`);

  // Edit the time (no bookings, so any time on the day).
  await page.getByTestId("trip-edit-open").click();
  const edit = page.getByTestId("edit-trip-dialog");
  await edit.locator("#edit-departure").fill("03:30");
  await edit.locator("#edit-arrival").fill("04:30");
  await page.getByTestId("edit-trip-save").click();
  await expect(edit).toHaveCount(0);
  await expect(page.getByTestId("trip-page")).toContainText("03:30");

  // Cancel: no bookings, so the dialog lists nothing and the page reads cancelled.
  await page.getByTestId("trip-cancel-open").click();
  await expect(page.getByTestId("cancel-trip-none")).toBeVisible();
  await expect(page.getByTestId("cancel-trip-lines")).toHaveCount(0);
  await page.getByTestId("cancel-trip-confirm").click();
  await expect(page.getByTestId("cancel-trip-dialog")).toHaveCount(0);
  await expect(page.getByTestId("trip-status").first()).toHaveText("ยกเลิกแล้ว");

  // The staff home renders (a list, or its empty state).
  const staffContext = await browser.newContext();
  try {
    const staffPage = await staffContext.newPage();
    await login(staffPage, ACCOUNTS.staff);
    await staffPage.goto("/staff");
    await expect(staffPage.getByTestId("staff-home")).toBeVisible();
  } finally {
    await staffContext.close();
  }
});
