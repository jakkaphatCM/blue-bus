export const DEFAULT_PROXY_TARGET = "http://localhost:8080";

export interface ApiEnv {
  publicBase?: string;
  proxyTarget?: string;
}

const trimSlashes = (value: string): string => value.replace(/\/+$/, "");

/** A relative base (the default `/`) means the browser calls its own origin and Next rewrites to the API. */
export function isRelativeBase(publicBase: string | undefined): boolean {
  return publicBase === undefined || publicBase.startsWith("/");
}

/**
 * Base URL for axios. On the server a relative base cannot work (no page
 * origin), so it goes straight to the absolute proxy target.
 */
export function apiBaseURL(env: ApiEnv, isServer: boolean): string {
  const base = trimSlashes(env.publicBase ?? "/");
  if (isServer && isRelativeBase(env.publicBase)) {
    return trimSlashes(env.proxyTarget ?? DEFAULT_PROXY_TARGET) + base;
  }
  return base;
}

/** next.config rewrites: only for a relative base; never touches /api/auth/*. */
export function apiRewrites(env: ApiEnv): { source: string; destination: string }[] {
  if (!isRelativeBase(env.publicBase)) return [];
  const target = trimSlashes(env.proxyTarget ?? DEFAULT_PROXY_TARGET);
  return [{ source: "/api/v1/:path*", destination: `${target}/api/v1/:path*` }];
}
