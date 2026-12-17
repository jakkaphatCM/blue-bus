import { expect, test } from "@playwright/test";
import { API_URL } from "./env";
import { ACCOUNTS, createPaidBooking, login } from "./helpers";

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
  method: "GET" | "POST" | "PUT" | "DELETE",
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

// Feature 25: a staff member checks in a whole booking by its reference; the admin sees the count.
test("staff checks in a booking by reference and the admin sees it", async ({ page, browser }) => {
  const token = await adminToken();
  // Leaves in 60 minutes: inside the 2h check-in window, outside the 15m booking cutoff.
  const departure = new Date(Date.now() + 60 * 60_000);
  const tripId = await createOneOffTrip(
    token,
    departure.toISOString(),
    new Date(departure.getTime() + 60 * 60_000).toISOString(),
  );
  const staffList = await call<Item & { email: string }>("GET", "/api/v1/admin/staff", token);
  const staff = staffList.items.find((s) => s.email === ACCOUNTS.checkInStaff.email);
  if (!staff) throw new Error("the E2E staff account is not listed");
  // Only this trip is assigned (and removed again): a dedicated account, so staff-assignment.spec is unaffected.
  await call("PUT", `/api/v1/admin/staff/${staff.id}/trips/${tripId}`, token);

  const staffContext = await browser.newContext();
  try {
    const booking = await createPaidBooking(
      ACCOUNTS.customer,
      tripId,
      ["1A", "1B"],
      [
        { fullName: "สมชาย ใจดี", idNumber: "1103701234521" },
        { fullName: "สมหญิง ใจงาม", idNumber: "1103701234539" },
      ],
    );

    // The Staff home shows 0/2 on this trip (table and cards both exist; the visible one is used).
    const staffPage = await staffContext.newPage();
    await login(staffPage, ACCOUNTS.checkInStaff);
    await staffPage.goto("/staff");
    const row = staffPage
      .locator('[data-testid="staff-trip-row"]:visible')
      .filter({ has: staffPage.locator(`a[href$="/staff/trips/${tripId}"]`) });
    await expect(row.getByTestId("staff-trip-checkin")).toContainText("0/2");
    await row.getByTestId("staff-trip-open").click();
    await expect(staffPage.getByTestId("staff-trip-page")).toBeVisible();
    await expect(staffPage.getByTestId("scan-button")).toBeVisible();
    await expect(staffPage.getByTestId("scan-button")).toHaveAttribute("href", /\/scan$/);

    // MAN-02: the seat tab draws the bus from the manifest's layout; both
    // booked seats read "not arrived" and a tapped seat offers check-in.
    await staffPage.getByTestId("staff-trip-tab-seats").click();
    await expect(staffPage.getByTestId("seat-counts")).toContainText("ยังไม่มา 2");
    await expect(staffPage.getByTestId("seat-view-1A")).toHaveAttribute("data-look", "notArrived");
    await expect(staffPage.getByTestId("seat-view-2A")).toHaveAttribute("data-look", "empty");
    await staffPage.getByTestId("seat-view-1B").click();
    await expect(staffPage.getByTestId("seat-card")).toContainText("สมหญิง ใจงาม");
    await expect(staffPage.getByTestId("seat-card").getByTestId("manifest-check-in")).toBeEnabled();
    await staffPage.getByTestId("staff-trip-tab-manifest").click();

    // Look the booking up by its reference and check every ticket in.
    await staffPage.getByTestId("lookup-reference").fill(booking.reference);
    await staffPage.getByTestId("lookup-submit").click();
    await expect(staffPage.getByTestId("lookup-ticket")).toHaveCount(2);
    await staffPage.getByTestId("lookup-check-in-all").click();
    await expect(staffPage.getByTestId("lookup-summary-note")).toBeVisible();
    await staffPage.getByTestId("lookup-done").click();
    await expect(staffPage.getByTestId("check-in-summary")).toContainText(/2\s*\/\s*2/);
    await expect(
      staffPage.locator('[data-testid="manifest-row"]:visible [data-testid="manifest-check-in"]'),
    ).toHaveCount(0);

    // The same lookup again: both rows read as already checked in, with no button.
    await staffPage.getByTestId("lookup-reference").fill(booking.reference);
    await staffPage.getByTestId("lookup-submit").click();
    const tickets = staffPage.getByTestId("lookup-ticket");
    await expect(tickets).toHaveCount(2);
    for (const ticket of await tickets.all()) {
      await expect(ticket).toHaveAttribute("data-outcome", "already_checked_in");
    }
    await expect(staffPage.getByTestId("lookup-check-in")).toHaveCount(0);
    await expect(staffPage.getByTestId("lookup-check-in-all")).toHaveCount(0);
    await staffPage.getByTestId("lookup-done").click();

    // The seat tab follows: both seats now read checked in.
    await staffPage.getByTestId("staff-trip-tab-seats").click();
    await expect(staffPage.getByTestId("seat-view-1A")).toHaveAttribute("data-look", "checkedIn");
    await expect(staffPage.getByTestId("seat-view-1B")).toHaveAttribute("data-look", "checkedIn");
    await expect(staffPage.getByTestId("seat-counts")).toContainText("มาแล้ว 2");

    // The admin sees the count on the trip page and no check-in buttons on the passengers page.
    await login(page, ACCOUNTS.admin);
    await page.goto(`/admin/trips/${tripId}`);
    await expect(page.getByTestId("trip-passengers-summary")).toContainText("เช็กอิน 2/2");
    await page.getByTestId("trip-passengers-link").click();
    await expect(page.getByTestId("admin-passengers-page")).toBeVisible();
    await expect(page.locator('[data-testid="manifest-row"]:visible')).toHaveCount(2);
    await expect(page.getByTestId("manifest-check-in")).toHaveCount(0);
  } finally {
    await staffContext.close();
    await call("DELETE", `/api/v1/admin/staff/${staff.id}/trips/${tripId}`, token).catch(
      () => undefined,
    );
    await call("POST", `/api/v1/admin/trips/${tripId}/cancel`, token).catch(() => undefined);
  }
});
