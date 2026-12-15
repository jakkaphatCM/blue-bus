/** The `images` settings next.config.ts derives from the bus photo origin. */
export interface BusImagePattern {
  remotePattern: { protocol: "http" | "https"; hostname: string; port: string; pathname: string };
  /** `images.dangerouslyAllowLocalIP`: the optimizer may fetch from a private address. */
  allowLocalIP: boolean;
}

const DEV_ORIGIN = "http://localhost:9000";

/**
 * Bus photos come from the object store's public origin (MinIO on :9000 in
 * dev). A production build must name it (no silent localhost default) and never
 * lets the optimizer fetch private addresses; dev and the next dev E2E may, for
 * a local store only. Read by next.config.ts, which throws at load if this does.
 */
export function busImagePattern(origin: string | undefined, nodeEnv: string | undefined) {
  const production = nodeEnv === "production";
  // An empty value counts as unset.
  const given = origin === "" ? undefined : origin;
  if (production && given === undefined) {
    throw new Error("NEXT_PUBLIC_BUS_IMAGE_ORIGIN must be set for a production build");
  }
  const url = new URL(given ?? DEV_ORIGIN);
  const local = ["localhost", "127.0.0.1"].includes(url.hostname);
  return {
    remotePattern: {
      protocol: url.protocol === "https:" ? "https" : "http",
      hostname: url.hostname,
      port: url.port,
      pathname: "/**",
    },
    allowLocalIP: local && !production,
  } satisfies BusImagePattern;
}
