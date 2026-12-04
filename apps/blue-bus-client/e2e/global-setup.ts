import { execFileSync } from "node:child_process";
import { API_DIR, API_ENV, MAILPIT_URL } from "./env";
import { E2E_MAIL_QUERY, SEEDED_ACCOUNTS } from "./helpers";

// Deleting users cascades to sessions, reset tokens and holds, and freeing a
// hold clears its seats (trip_seats.hold_id is ON DELETE SET NULL). TRUNCATE
// ... CASCADE would reach trip_seats through holds and wipe every seat map.
const DELETE_USERS = "DELETE FROM users";

// A paid booking leaves its seats `booked`. They link to bookings only through
// booking_items, which cascade away with the users, so nothing frees them and
// the next run would find them taken. Like the delete above, this is safe only
// because setup runs with no traffic.
const RESET_BOOKED_SEATS = "UPDATE trip_seats SET status = 'available' WHERE status = 'booked'";

/**
 * Runs after the webServers are up (the API command already created and
 * migrated bluebus_e2e): removes every user with their sessions and holds,
 * creates the seeded accounts, seeds the catalogue (idempotent: today and the
 * next two days of trips) and drops earlier E2E mail, so every run starts
 * from the same state.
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
      `psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d ${API_ENV.DB_NAME} -c "${DELETE_USERS}" -c "${RESET_BOOKED_SEATS}"`,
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

  execFileSync("go", ["run", "./cmd/app", "seed", "--days", "2"], {
    cwd: API_DIR,
    env: { ...process.env, ...API_ENV },
    stdio: ["ignore", "ignore", "inherit"],
  });

  // Only E2E mail: the developer's own Mailpit messages stay.
  const query = encodeURIComponent(E2E_MAIL_QUERY);
  const response = await fetch(`${MAILPIT_URL}/api/v1/search?query=${query}`, {
    method: "DELETE",
  });
  if (!response.ok) throw new Error(`Mailpit cleanup: HTTP ${String(response.status)}`);
}

// Playwright loads globalSetup through the module's default export.
export default globalSetup;
