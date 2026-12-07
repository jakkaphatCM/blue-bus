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
  method: "GET" | "POST" | "PATCH",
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

/** A one-off trip tomorrow 03:00-04:00 (Bangkok) on a bus with no clash; no bookings. */
async function createOneOffTrip(token: string): Promise<string> {
  const day = bangkokDay.format(new Date(Date.now() + 86_400_000));
  const departureAt = `${day}T03:00:00+07:00`;
  const arrivalAt = `${day}T04:00:00+07:00`;
  const routes = await call<Item & { usable: boolean }>("GET", "/api/v1/admin/routes", token);
  const route = routes.items.find((r) => r.usable);
  const buses = await call<
    Item & { status: string; tripConflicts: unknown[] | null; slotConflicts: unknown[] | null }
  >(
    "GET",
    `/api/v1/admin/buses?departureAt=${encodeURIComponent(departureAt)}&arrivalAt=${encodeURIComponent(arrivalAt)}`,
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
  const tripId = await createOneOffTrip(token);

  await login(page, ACCOUNTS.admin);
  await page.goto(`/admin/trips/${tripId}`);
  await expect(page.getByTestId("trip-page")).toBeVisible();
  await expect(page.getByTestId("trip-status").first()).toHaveText("ตามกำหนด");

  // Close booking, then reopen it.
  const toggle = page.getByTestId("trip-booking-switch");
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "true");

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

  // Staff (made Supervisor) sees the staff home.
  const staffList = await call<Item & { email: string }>("GET", "/api/v1/admin/staff", token);
  const staff = staffList.items.find((s) => s.email === ACCOUNTS.staff.email);
  if (!staff) throw new Error("seeded staff user not in the staff list");
  await call("PATCH", `/api/v1/admin/staff/${staff.id}`, token, { preset: "supervisor" });
  try {
    const staffPage = await (await browser.newContext()).newPage();
    await login(staffPage, ACCOUNTS.staff);
    await staffPage.goto("/staff");
    await expect(staffPage.getByTestId("staff-home")).toBeVisible();
    await expect(
      staffPage
        .getByTestId("staff-trips-empty")
        .or(staffPage.getByTestId("staff-trip-table"))
        .or(staffPage.getByTestId("staff-trip-cards"))
        .first(),
    ).toBeAttached();
  } finally {
    await call("PATCH", `/api/v1/admin/staff/${staff.id}`, token, { preset: "checker" });
  }
});
