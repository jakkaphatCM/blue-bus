// Module-scoped token cache written synchronously by AccessTokenSync (in
// app/providers.tsx) during render — before any descendant data hooks mount —
// so the axios request interceptor can read it without an async getSession()
// network call. In-memory only: tokens never touch localStorage.
let accessToken: string | undefined;

export function setAccessToken(token: string | undefined): void {
  accessToken = token;
}

export function getAccessToken(): string | undefined {
  return accessToken;
}
