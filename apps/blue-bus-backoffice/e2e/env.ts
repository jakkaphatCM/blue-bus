/**
 * Fixed values for the backoffice E2E stack: a dedicated API on :8082 against
 * the `bluebus_e2e_bo` database and a dev backoffice on :3101, so a run never
 * touches the regular dev servers, the dev database or the client's E2E
 * database (`bluebus_e2e`, :8081/:3100). The secrets are test-only values;
 * the API takes DB_USERNAME and DB_PASSWORD from its own `.env`.
 */
export const BACKOFFICE_URL = "http://localhost:3101";
export const API_URL = "http://localhost:8082";
export const MAILPIT_URL = "http://localhost:8025";
export const API_DIR = new URL("../../blue-bus-api/", import.meta.url).pathname;
export const E2E_DB = "bluebus_e2e_bo";

export const API_ENV = {
  APP_ENV: "development",
  PORT: "8082",
  DB_NAME: E2E_DB,
  // Reset links for admin and staff accounts point at this backoffice (D9).
  BACKOFFICE_URL,
  CORS_ALLOW_ORIGINS: BACKOFFICE_URL,
  DOCS_ENABLED: "false",
  JWT_ACCESS_SECRET: "e2e-only-jwt-access-secret-0123456789abcdef",
  GOOGLE_CLIENT_ID: "e2e-google-client-id-unused",
  TICKET_QR_SECRET: "e2e-only-ticket-qr-secret-not-for-prod-000001",
  // Pinned: the API .env may select omise, and the specs drive the simulator.
  PAYMENT_GATEWAY: "simulator",
  PAYMENT_CALLBACK_SECRET: "e2e-only-payment-callback-secret-not-for-prod-0001",
  PAYMENT_CALLBACK_URL: `${API_URL}/api/v1/payments/callback`,
  // Its own bucket (created by minio-init); the other STORAGE_* come from .env.
  STORAGE_BUCKET: "bluebus-e2e-bo",
  STORAGE_PUBLIC_BASE_URL: "http://localhost:9000/bluebus-e2e-bo",
};

export const BACKOFFICE_ENV = {
  NEXT_PUBLIC_API_BASE_URL: API_URL,
  AUTH_URL: BACKOFFICE_URL,
  AUTH_TRUST_HOST: "true",
  AUTH_SECRET: "e2e-only-auth-secret-0123456789abcdef0123456789",
};
