import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

// Bus photos come from the object store's public origin (MinIO on :9000 in dev).
const busImageOrigin = new URL(process.env.NEXT_PUBLIC_BUS_IMAGE_ORIGIN ?? "http://localhost:9000");
const busImageLocal = ["localhost", "127.0.0.1"].includes(busImageOrigin.hostname);

const nextConfig: NextConfig = {
  images: {
    remotePatterns: [
      {
        protocol: busImageOrigin.protocol === "https:" ? "https" : "http",
        hostname: busImageOrigin.hostname,
        port: busImageOrigin.port,
        pathname: "/**",
      },
    ],
    // The store serves photos with max-age=3600; a replace gets a new url.
    minimumCacheTTL: 3600,
    // The optimizer refuses private addresses unless allowed; only for a local store.
    ...(busImageLocal ? { dangerouslyAllowLocalIP: true } : {}),
  },
};

// Next.js requires this config as a default export (framework file carve-out).
export default withNextIntl(nextConfig);
