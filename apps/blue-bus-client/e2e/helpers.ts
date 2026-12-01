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
} as const satisfies Record<string, Account | ResettableAccount>;

/** Accounts global-setup creates before the run. */
export const SEEDED_ACCOUNTS: readonly Account[] = [
  ACCOUNTS.customer,
  ACCOUNTS.staff,
  ACCOUNTS.resetCustomer,
  ACCOUNTS.usedLinkCustomer,
  ACCOUNTS.signedInResetCustomer,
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
