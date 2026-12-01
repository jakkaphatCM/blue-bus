import { execFileSync } from "node:child_process";
import { API_DIR, API_ENV, MAILPIT_URL } from "./env";
import { E2E_MAIL_QUERY, SEEDED_ACCOUNTS } from "./helpers";

const TRUNCATE = "TRUNCATE users, sessions, password_reset_tokens RESTART IDENTITY CASCADE";

/**
 * Runs after the webServers are up (the API command already created and
 * migrated bluebus_e2e): empties the auth tables, creates the seeded
 * accounts and drops earlier E2E mail, so every run starts from the same
 * state.
 */
async function globalSetup() {
  execFileSync(
    "docker",
    [
      "compose",
      "exec",
      "-T",
      "postgres",
      "sh",
      "-c",
      `psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d ${API_ENV.DB_NAME} -c "${TRUNCATE}"`,
    ],
    { cwd: API_DIR, stdio: ["ignore", "inherit", "inherit"] },
  );

  for (const account of SEEDED_ACCOUNTS) {
    execFileSync(
      "go",
      [
        "run",
        "./cmd/app",
        "create-user",
        "--role",
        account.role,
        "--email",
        account.email,
        "--name",
        account.name,
        "--password-stdin",
      ],
      {
        cwd: API_DIR,
        env: { ...process.env, ...API_ENV },
        input: `${account.password}\n`,
        stdio: ["pipe", "ignore", "inherit"],
      },
    );
  }

  // Only E2E mail: the developer's own Mailpit messages stay.
  const query = encodeURIComponent(E2E_MAIL_QUERY);
  const response = await fetch(`${MAILPIT_URL}/api/v1/search?query=${query}`, {
    method: "DELETE",
  });
  if (!response.ok) throw new Error(`Mailpit cleanup: HTTP ${String(response.status)}`);
}

// Playwright loads globalSetup through the module's default export.
export default globalSetup;
