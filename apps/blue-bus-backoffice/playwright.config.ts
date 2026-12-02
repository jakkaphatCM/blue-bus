import { defineConfig, devices } from "@playwright/test";
import { API_DIR, API_ENV, API_URL, BACKOFFICE_ENV, BACKOFFICE_URL, E2E_DB } from "./e2e/env";

// The webServers start before globalSetup, and the API pings its database on
// start, so the API command creates and migrates the E2E database itself.
export default defineConfig({
  testDir: "./e2e",
  globalSetup: "./e2e/global-setup.ts",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: 0,
  workers: process.env.CI ? 1 : 2,
  reporter: process.env.CI ? "list" : [["list"], ["html", { open: "never" }]],
  timeout: 60_000,
  expect: { timeout: 15_000 },
  use: {
    baseURL: BACKOFFICE_URL,
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: [
    {
      command: `task db:up db:e2e:create migrate:e2e E2E_DB=${E2E_DB} && go run ./cmd/app serve`,
      cwd: API_DIR,
      env: API_ENV,
      url: `${API_URL}/health`,
      timeout: 180_000,
      reuseExistingServer: false,
      gracefulShutdown: { signal: "SIGTERM", timeout: 5_000 },
    },
    {
      command: "pnpm next dev -p 3101",
      env: BACKOFFICE_ENV,
      url: `${BACKOFFICE_URL}/login`,
      timeout: 180_000,
      reuseExistingServer: false,
      gracefulShutdown: { signal: "SIGTERM", timeout: 5_000 },
    },
  ],
});
