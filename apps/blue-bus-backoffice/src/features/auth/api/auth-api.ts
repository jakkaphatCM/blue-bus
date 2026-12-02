import { api } from "@/service/api";
import type { BackendSession } from "../types";

/** Success envelope of the `auth.session` endpoints. */
interface SessionEnvelope {
  apiVersion: string;
  data: { kind: "auth.session"; item: BackendSession };
}

const AUTH_PATH = "/api/v1/auth";

// These calls run on the server inside Auth.js (authorize, jwt and signOut in
// src/auth.ts). `skipAuth` stops the axios interceptor from calling auth() to
// inject a session token, which would re-enter the jwt callback. Each one
// throws the axios error; read it with parseApiError.

async function postSession(path: string, body: Record<string, string>): Promise<BackendSession> {
  const res = await api.post<SessionEnvelope>(`${AUTH_PATH}${path}`, body, { skipAuth: true });
  return res.data.data.item;
}

export function loginRequest(email: string, password: string): Promise<BackendSession> {
  return postSession("/login", { email, password, app: "backoffice" });
}

export function refreshRequest(refreshToken: string): Promise<BackendSession> {
  return postSession("/refresh", { refreshToken });
}

export async function logoutRequest(accessToken: string): Promise<void> {
  await api.post(`${AUTH_PATH}/logout`, undefined, {
    skipAuth: true,
    headers: { Authorization: `Bearer ${accessToken}` },
  });
}
