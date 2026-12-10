import { expect, type Page } from "@playwright/test";
import { CLIENT_URL, MAILPIT_URL } from "./env";

export interface Account {
  name: string;
  email: string;
  password: string;
  role: "customer" | "staff" | "admin";
}

export interface ResettableAccount extends Account {
  /** The password the reset specs change to. */
  newPassword: string;
}

/**
 * Every E2E account. All but `newCustomer` are created by global-setup on a
 * freshly truncated `bluebus_e2e`; `newCustomer` is registered through the UI.
 * Specs that change a password get an account of their own, so specs stay
 * independent when they run in parallel.
 */
export const ACCOUNTS = {
  customer: {
    name: "Malee Customer",
    email: "customer@e2e.bluebus.local",
    password: "customer-pass-123",
    role: "customer",
  },
  staff: {
    name: "Somsak Staff",
    email: "staff@e2e.bluebus.local",
    password: "staff-pass-123",
    role: "staff",
  },
  newCustomer: {
    name: "Nok Newcomer",
    email: "new.customer@e2e.bluebus.local",
    password: "newcomer-pass-123",
    role: "customer",
  },
  resetCustomer: {
    name: "Ratana Reset",
    email: "reset.customer@e2e.bluebus.local",
    password: "reset-old-pass-123",
    newPassword: "reset-new-pass-456",
    role: "customer",
  },
  usedLinkCustomer: {
    name: "Udom Usedlink",
    email: "used-link.customer@e2e.bluebus.local",
    password: "used-old-pass-123",
    newPassword: "used-new-pass-456",
    role: "customer",
  },
  signedInResetCustomer: {
    name: "Sudarat Signedin",
    email: "signed-in-reset.customer@e2e.bluebus.local",
    password: "signed-in-old-pass-123",
    newPassword: "signed-in-new-pass-456",
    role: "customer",
  },
  rivalCustomer: {
    name: "Rawee Rival",
    email: "rival@e2e.bluebus.local",
    password: "rival-pass-123",
    role: "customer",
  },
  bookingCustomer: {
    name: "Busaba Booker",
    email: "booker@e2e.bluebus.local",
    password: "booker-pass-123",
    role: "customer",
  },
  payingCustomer: {
    name: "Pimchanok Payer",
    email: "payer@e2e.bluebus.local",
    password: "payer-pass-123",
    role: "customer",
  },
  cancelCustomer: {
    name: "Chanida Canceller",
    email: "canceller@e2e.bluebus.local",
    password: "canceller-pass-123",
    role: "customer",
  },
  requestCustomer: {
    name: "Rungrat Requester",
    email: "requester@e2e.bluebus.local",
    password: "requester-pass-123",
    role: "customer",
  },
  roundTripCustomer: {
    name: "Rotjana Roundtrip",
    email: "roundtrip@e2e.bluebus.local",
    password: "roundtrip-pass-123",
    role: "customer",
  },
  roundTripCancelCustomer: {
    name: "Ratchanee Roundcancel",
    email: "roundtrip-cancel@e2e.bluebus.local",
    password: "roundtrip-cancel-pass-123",
    role: "customer",
  },
} as const satisfies Record<string, Account | ResettableAccount>;

/** Accounts global-setup creates before the run. */
export const SEEDED_ACCOUNTS: readonly Account[] = [
  ACCOUNTS.customer,
  ACCOUNTS.staff,
  ACCOUNTS.resetCustomer,
  ACCOUNTS.usedLinkCustomer,
  ACCOUNTS.signedInResetCustomer,
  ACCOUNTS.rivalCustomer,
  ACCOUNTS.bookingCustomer,
  ACCOUNTS.payingCustomer,
  ACCOUNTS.cancelCustomer,
  ACCOUNTS.requestCustomer,
  ACCOUNTS.roundTripCustomer,
  ACCOUNTS.roundTripCancelCustomer,
];

/** A password no E2E account has. */
export const WRONG_PASSWORD = "not-the-password-999";

/** Mailpit search matching every message sent to an E2E account. */
export const E2E_MAIL_QUERY = 'to:"e2e.bluebus.local"';

/** Fills and submits the login form on the current page. */
export async function submitLogin(page: Page, account: Pick<Account, "email" | "password">) {
  await page.getByTestId("login-email").fill(account.email);
  await page.getByTestId("login-password").fill(account.password);
  await page.getByTestId("login-submit").click();
}

/**
 * Signs in from /login and waits until the app has left /login and the
 * header shows the user. The header turns signed-in before the redirect
 * lands, and the user menu closes on navigation, so a caller that opens the
 * menu any earlier can see it close under the click.
 */
export async function login(page: Page, account: Pick<Account, "email" | "password">) {
  await page.goto("/login");
  await submitLogin(page, account);
  await expect(page).not.toHaveURL(/\/login(\?|$)/);
  await expect(page.getByTestId("user-menu-name")).toBeVisible();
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
  const link = new URL(match[0]);
  return `${CLIENT_URL}${link.pathname}${link.search}`;
}

/**
 * The reset link from the newest mail to `email`, on the E2E client origin.
 * The API sends reset mail asynchronously, so this polls Mailpit until the
 * mail arrives (bounded by the toPass timeout).
 */
export async function latestResetLink(email: string): Promise<string> {
  let link = "";
  await expect(async () => {
    link = await findResetLink(email);
  }).toPass({ timeout: 15_000 });
  return link;
}

const bangkokDay = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Bangkok",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

/** The Bangkok calendar day `offsetDays` from today, as `YYYY-MM-DD`. */
export function bangkokDateKey(offsetDays: number): string {
  return bangkokDay.format(new Date(Date.now() + offsetDays * 86_400_000));
}

/**
 * A seeded route (seed fixtures, both stations active): `search` is typed
 * into the station picker's search box (the station's name, not the province:
 * กรุงเทพมหานคร and เชียงใหม่ have several stations), and the option must show
 * both `province` and the Thai station `name`.
 */
export const SEED_ROUTE = {
  from: { search: "หมอชิต", province: "กรุงเทพมหานคร", name: "หมอชิต 2" },
  to: { search: "อาเขต", province: "เชียงใหม่", name: "อาเขต" },
} as const;

/** Opens the `kind` station picker, filters it and clicks the station. */
export async function pickStation(
  page: Page,
  kind: "from" | "to",
  station: { search: string; province: string; name: string },
) {
  await page.getByTestId(`search-${kind}`).click();
  await page.getByTestId("station-search").fill(station.search);
  await page
    .locator('[data-testid^="station-option-"]')
    .filter({ hasText: station.province })
    .filter({ hasText: station.name })
    .click();
}

/** Opens the date picker, steps to the month of `dateKey` and clicks the day. */
export async function pickDate(page: Page, dateKey: string) {
  await page.getByTestId("search-date").click();
  if (dateKey.slice(0, 7) !== bangkokDateKey(0).slice(0, 7)) {
    await page.getByTestId("calendar-next").click();
  }
  await page.getByTestId(`calendar-day-${dateKey}`).click();
}

/**
 * Opens the return date picker, steps to the month of `dateKey` and clicks the
 * day. With no return date yet the picker opens on the departure month
 * (`departKey`), not today's.
 */
export async function pickReturnDate(page: Page, dateKey: string, departKey: string) {
  await page.getByTestId("search-return-date").click();
  if (dateKey.slice(0, 7) !== departKey.slice(0, 7)) {
    await page.getByTestId("calendar-next").click();
  }
  await page.getByTestId(`calendar-day-${dateKey}`).click();
}

/**
 * Searches SEED_ROUTE for tomorrow (Bangkok) from the home page and opens the
 * seat map of result number `cardIndex`. The seed runs three trips a day on
 * this route, ordered by departure. The passenger count is the number of
 * seats the test then picks.
 */
export async function openSeatMap(
  page: Page,
  { cardIndex, dayOffset = 1 }: { cardIndex: number; dayOffset?: number },
) {
  await page.goto("/");
  await pickStation(page, "from", SEED_ROUTE.from);
  await pickStation(page, "to", SEED_ROUTE.to);
  await pickDate(page, bangkokDateKey(dayOffset));
  await page.getByTestId("search-submit").click();
  await page.getByTestId("trip-card").nth(cardIndex).click();
  await expect(page).toHaveURL(/\/trips\/[^/]+\/seats$/);
  await expect(page.getByTestId("seat-map")).toBeVisible();
}
