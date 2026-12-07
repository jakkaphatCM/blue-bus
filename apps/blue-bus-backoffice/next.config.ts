import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";
import { apiRewrites } from "./src/lib/api-base";

const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

const nextConfig: NextConfig = {
  // A relative NEXT_PUBLIC_API_BASE_URL proxies /api/v1 to the Go API (phone
  // testing over https, see README); an absolute one adds nothing.
  rewrites: async () =>
    apiRewrites({
      publicBase: process.env.NEXT_PUBLIC_API_BASE_URL,
      proxyTarget: process.env.API_PROXY_TARGET,
    }),
};

// Next.js requires this config as a default export (framework file carve-out).
export default withNextIntl(nextConfig);
