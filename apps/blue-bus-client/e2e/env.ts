/**
 * Fixed values for the E2E stack: a dedicated API on :8081 against the
 * `bluebus_e2e` database and a dev client on :3100, so a run never touches
 * the regular dev servers or the dev database. The secrets are test-only
 * values; the API takes DB_USERNAME and DB_PASSWORD from its own `.env`.
 */
export const CLIENT_URL = "http://localhost:3100";
export const API_URL = "http://localhost:8081";
export const MAILPIT_URL = "http://localhost:8025";
export const API_DIR = new URL("../../blue-bus-api/", import.meta.url).pathname;

export const API_ENV = {
  APP_ENV: "development",
  PORT: "8081",
  DB_NAME: "bluebus_e2e",
  CLIENT_URL,
  CORS_ALLOW_ORIGINS: CLIENT_URL,
  DOCS_ENABLED: "false",
  JWT_ACCESS_SECRET: "e2e-only-jwt-access-secret-0123456789abcdef",
  GOOGLE_CLIENT_ID: "e2e-google-client-id-unused",
  TICKET_QR_SECRET: "e2e-only-ticket-qr-secret-not-for-prod-000001",
  // Pinned: the API .env may select omise, and the specs drive the simulator.
  PAYMENT_GATEWAY: "simulator",
  PAYMENT_CALLBACK_SECRET: "e2e-only-payment-callback-secret-not-for-prod-0001",
  PAYMENT_CALLBACK_URL: `${API_URL}/api/v1/payments/callback`,
  // Its own bucket (created by minio-init); the other STORAGE_* come from .env.
  STORAGE_BUCKET: "bluebus-e2e",
  STORAGE_PUBLIC_BASE_URL: "http://localhost:9000/bluebus-e2e",
  PAYMENT_CALLBACK_DELAY: "1s",
};

export const CLIENT_ENV = {
  NEXT_PUBLIC_API_BASE_URL: API_URL,
  // Origin of API_ENV.STORAGE_PUBLIC_BASE_URL, for next/image.
  NEXT_PUBLIC_BUS_IMAGE_ORIGIN: "http://localhost:9000",
  AUTH_URL: CLIENT_URL,
  AUTH_TRUST_HOST: "true",
  AUTH_SECRET: "e2e-only-auth-secret-0123456789abcdef0123456789",
};
