import { expect, type Page } from "@playwright/test";
import { API_URL, MAILPIT_URL } from "./env";

export interface Account {
  name: string;
  email: string;
  password: string;
  role: "customer" | "staff" | "admin";
}

export interface ResettableAccount extends Account {
  /** The password the reset spec changes to. */
  newPassword: string;
}

/**
 * Every backoffice E2E account, created by global-setup on a freshly
 * truncated `bluebus_e2e_bo`. The domain is unique to this suite, so the
 * Mailpit cleanup never touches the client suite's mail. The reset spec
 * changes a password, so it gets an account of its own and specs stay
 * independent when they run in parallel.
 */
export const ACCOUNTS = {
  admin: {
    name: "Anong Admin",
    email: "admin@e2e-bo.bluebus.local",
    password: "admin-pass-123",
    role: "admin",
  },
  staff: {
    name: "Somchai Staff",
    email: "staff@e2e-bo.bluebus.local",
    password: "staff-pass-123",
    role: "staff",
  },
  checkInStaff: {
    name: "Kanya Checker",
    email: "checkin.staff@e2e-bo.bluebus.local",
    password: "checkin-pass-123",
    role: "staff",
  },
  inactiveStaff: {
    name: "Idle Staff",
    email: "inactive.staff@e2e-bo.bluebus.local",
    password: "inactive-pass-123",
    role: "staff",
  },
  customer: {
    name: "Malee Customer",
    email: "customer@e2e-bo.bluebus.local",
    password: "customer-pass-123",
    role: "customer",
  },
  resetStaff: {
    name: "Ratana Reset",
    email: "reset.staff@e2e-bo.bluebus.local",
    password: "reset-old-pass-123",
    newPassword: "reset-new-pass-456",
    role: "staff",
  },
  profileStaff: {
    name: "Pimchai Profile",
    email: "profile.staff@e2e-bo.bluebus.local",
    password: "profile-old-pass-123",
    newPassword: "profile-new-pass-456",
    role: "staff",
  },
  languageAdmin: {
    name: "Lalita Language",
    email: "language.admin@e2e-bo.bluebus.local",
    password: "language-pass-123",
    role: "admin",
  },
  requester: {
    name: "Rungrat Requester",
    email: "requester@e2e-bo.bluebus.local",
    password: "requester-pass-123",
    role: "customer",
  },
  booker: {
    name: "Benja Booker",
    email: "booker@e2e-bo.bluebus.local",
    password: "booker-pass-123",
    role: "customer",
  },
} as const satisfies Record<string, Account | ResettableAccount>;

/** Accounts global-setup creates before the run. */
export const SEEDED_ACCOUNTS: readonly Account[] = [
  ACCOUNTS.admin,
  ACCOUNTS.staff,
  ACCOUNTS.checkInStaff,
  ACCOUNTS.inactiveStaff,
  ACCOUNTS.customer,
  ACCOUNTS.resetStaff,
  ACCOUNTS.profileStaff,
  ACCOUNTS.languageAdmin,
  ACCOUNTS.requester,
  ACCOUNTS.booker,
];

/** Seeded accounts global-setup then deactivates with SQL. */
export const INACTIVE_ACCOUNTS: readonly Account[] = [ACCOUNTS.inactiveStaff];

/** Mailpit search matching every message sent to a backoffice E2E account. */
export const E2E_MAIL_QUERY = 'to:"e2e-bo.bluebus.local"';

/** Fills and submits the login form on the current page. */
export async function submitLogin(page: Page, account: Pick<Account, "email" | "password">) {
  await page.getByTestId("login-email").fill(account.email);
  await page.getByTestId("login-password").fill(account.password);
  await page.getByTestId("login-submit").click();
}

/**
 * Signs in from /login and waits until the signed-in shell shows the user,
 * which only renders inside the role's area.
 */
export async function login(page: Page, account: Pick<Account, "email" | "password">) {
  await page.goto("/login");
  await submitLogin(page, account);
  await expect(page.getByTestId("user-name")).toBeVisible();
}

/** Asks for a reset mail for `email` through /forgot-password. */
export async function requestPasswordReset(page: Page, email: string) {
  await page.goto("/forgot-password");
  await page.getByTestId("forgot-email").fill(email);
  await page.getByTestId("forgot-submit").click();
  await expect(page.getByTestId("forgot-sent")).toBeVisible();
}

interface MailpitSearch {
  messages: { ID: string }[];
}

interface MailpitMessage {
  Text: string;
}

async function mailpit<T>(path: string): Promise<T> {
  const response = await fetch(`${MAILPIT_URL}${path}`);
  if (!response.ok) throw new Error(`Mailpit ${path}: HTTP ${String(response.status)}`);
  return (await response.json()) as T;
}

async function findResetLink(email: string): Promise<string> {
  const query = encodeURIComponent(`to:"${email}"`);
  const { messages } = await mailpit<MailpitSearch>(`/api/v1/search?query=${query}`);
  const newest = messages[0];
  if (!newest) throw new Error(`no mail for ${email} yet`);
  const { Text } = await mailpit<MailpitMessage>(`/api/v1/message/${newest.ID}`);
  const match = /https?:\/\/[^\s"<>]+\/reset-password\?token=[^\s"<>]+/.exec(Text);
  if (!match) throw new Error(`no reset link in the newest mail for ${email}`);
  return match[0];
}

/**
 * The reset link exactly as mailed to `email` (unlike the client helper, it
 * is not rewritten to the E2E origin: the spec asserts the API built it from
 * BACKOFFICE_URL). The API sends reset mail asynchronously, so this polls
 * Mailpit until the mail arrives (bounded by the toPass timeout).
 */
export async function latestResetLink(email: string): Promise<string> {
  let link = "";
  await expect(async () => {
    link = await findResetLink(email);
  }).toPass({ timeout: 15_000 });
  return link;
}

interface Envelope<T> {
  data: { item: T; items: T[] };
}

async function api<T>(
  method: "GET" | "POST",
  path: string,
  {
    token,
    body,
    headers,
  }: { token?: string; body?: unknown; headers?: Record<string, string> } = {},
): Promise<Envelope<T>["data"]> {
  const response = await fetch(`${API_URL}${path}`, {
    method,
    headers: {
      ...(body === undefined ? {} : { "Content-Type": "application/json" }),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) {
    throw new Error(`${method} ${path}: HTTP ${String(response.status)} ${await response.text()}`);
  }
  return ((await response.json()) as Envelope<T>).data;
}

/**
 * Deletes what a catalogue spec created, as the Admin: the routes first (a
 * station with routes cannot be deleted), then the station. A row already
 * gone (404) is fine, so a failed test can still clean up what it got to.
 */
export async function deleteCatalogue({
  routeIds,
  stationId,
}: {
  routeIds: readonly string[];
  stationId: string | null;
}): Promise<void> {
  const session = await api<{ accessToken: string }>("POST", "/api/v1/auth/login", {
    body: { email: ACCOUNTS.admin.email, password: ACCOUNTS.admin.password, app: "backoffice" },
  });
  const token = session.item.accessToken;
  const paths = [
    ...routeIds.filter(Boolean).map((id) => `/api/v1/admin/routes/${encodeURIComponent(id)}`),
    ...(stationId ? [`/api/v1/admin/stations/${encodeURIComponent(stationId)}`] : []),
  ];
  for (const path of paths) {
    const response = await fetch(`${API_URL}${path}`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${token}` },
    });
    if (!response.ok && response.status !== 404) {
      throw new Error(`DELETE ${path}: HTTP ${String(response.status)} ${await response.text()}`);
    }
  }
}

/** Deletes a bus a spec created, as the Admin; a bus already gone (404) is fine. */
export async function deleteBus(busId: string): Promise<void> {
  const session = await api<{ accessToken: string }>("POST", "/api/v1/auth/login", {
    body: { email: ACCOUNTS.admin.email, password: ACCOUNTS.admin.password, app: "backoffice" },
  });
  const path = `/api/v1/admin/buses/${encodeURIComponent(busId)}`;
  const response = await fetch(`${API_URL}${path}`, {
    method: "DELETE",
    headers: { Authorization: `Bearer ${session.item.accessToken}` },
  });
  if (!response.ok && response.status !== 404) {
    throw new Error(`DELETE ${path}: HTTP ${String(response.status)} ${await response.text()}`);
  }
}

const bangkokDay = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Bangkok",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

interface Station {
  id: string;
  nameTh: string;
  province: string;
}

async function stationId(token: string, province: string, nameTh: string): Promise<string> {
  const { items } = await api<Station>("GET", "/api/v1/stations", { token });
  const station = items.find((s) => s.province === province && s.nameTh === nameTh);
  if (!station) throw new Error(`seeded station ${province} (${nameTh}) not found`);
  return station.id;
}

interface Order {
  id: string;
  status: string;
  bookings: { id: string; reference: string }[];
}

export interface E2EPassenger {
  fullName: string;
  idNumber: string;
}

/**
 * Drives the API as `account` (a seeded customer): holds `seats` on `tripId`, books them for
 * `passengers` (one per seat, in order), pays with a simulated success and waits for the
 * callback to pay the order. Returns the booking's id and reference.
 */
export async function createPaidBooking(
  account: Pick<Account, "email" | "password">,
  tripId: string,
  seats: string[],
  passengers: E2EPassenger[],
): Promise<{ id: string; reference: string }> {
  const session = await api<{ accessToken: string }>("POST", "/api/v1/auth/login", {
    body: { email: account.email, password: account.password, app: "client" },
  });
  const token = session.item.accessToken;

  const hold = await api<{ id: string }>("POST", "/api/v1/holds", {
    token,
    body: { legs: [{ tripId, seatNos: seats }] },
  });
  const created = await api<Order>("POST", "/api/v1/orders", {
    token,
    body: {
      holdId: hold.item.id,
      contact: { phone: "081-234-5678", email: account.email },
      passengers: passengers.map((p, i) => ({
        fullName: p.fullName,
        idType: "national_id",
        idNumber: p.idNumber,
        seats: [{ tripId, seatNo: seats[i] }],
      })),
    },
  });
  const orderPath = `/api/v1/orders/${created.item.id}`;

  await api("POST", `${orderPath}/payments`, {
    token,
    body: { outcome: "success" },
    headers: { "Idempotency-Key": `e2e-bo-${created.item.id}` },
  });
  // Only the simulator's signed callback pays the order.
  await expect(async () => {
    const { item } = await api<Order>("GET", orderPath, { token });
    expect(item.status).toBe("paid");
  }).toPass({ timeout: 15_000 });
  const [booking] = created.item.bookings;
  if (!booking) throw new Error("the order has no booking");
  return { id: booking.id, reference: booking.reference };
}

/**
 * Drives the API as `account` (a seeded customer): books `seat` on the first
 * seeded หมอชิต 2 → อาเขต trip two Bangkok days ahead (always more than the 24h
 * request cutoff) and pays it (`createPaidBooking`). Returns the booking and
 * the customer's token.
 */
export async function createPaidSeededBooking(
  account: Pick<Account, "email" | "password">,
  seat: string,
): Promise<{ id: string; reference: string; token: string }> {
  const session = await api<{ accessToken: string }>("POST", "/api/v1/auth/login", {
    body: { email: account.email, password: account.password, app: "client" },
  });
  const token = session.item.accessToken;

  const from = await stationId(token, "กรุงเทพมหานคร", "หมอชิต 2");
  const to = await stationId(token, "เชียงใหม่", "อาเขต");
  const date = bangkokDay.format(new Date(Date.now() + 2 * 86_400_000));
  const trips = await api<{ id: string }>(
    "GET",
    `/api/v1/trips?from=${from}&to=${to}&date=${date}`,
    {
      token,
    },
  );
  const trip = trips.items[0];
  if (!trip) throw new Error(`no seeded trip on ${date}`);

  const booking = await createPaidBooking(
    account,
    trip.id,
    [seat],
    [{ fullName: "สมชาย ใจดี", idNumber: "1103701234521" }],
  );
  return { ...booking, token };
}

/**
 * Leaves one pending cancellation request: a paid seeded booking
 * (`createPaidSeededBooking`) the customer asked to cancel. Returns the booking
 * reference the queue shows.
 */
export async function createPendingCancellationRequest(
  account: Pick<Account, "email" | "password">,
  seat: string,
): Promise<{ reference: string }> {
  const booking = await createPaidSeededBooking(account, seat);
  await api("POST", `/api/v1/bookings/${booking.id}/cancellation-request`, {
    token: booking.token,
    body: { reason: "change_of_plans" },
  });
  return { reference: booking.reference };
}
