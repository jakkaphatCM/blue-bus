import { expect, type Page } from "@playwright/test";
import { MAILPIT_URL } from "./env";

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
} as const satisfies Record<string, Account | ResettableAccount>;

/** Accounts global-setup creates before the run. */
export const SEEDED_ACCOUNTS: readonly Account[] = [
  ACCOUNTS.admin,
  ACCOUNTS.staff,
  ACCOUNTS.inactiveStaff,
  ACCOUNTS.customer,
  ACCOUNTS.resetStaff,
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
