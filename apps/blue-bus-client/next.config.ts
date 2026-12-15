import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";
import { busImagePattern } from "./src/lib/bus-image-config";

const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

// Throws in a production build when NEXT_PUBLIC_BUS_IMAGE_ORIGIN is unset.
const busImages = busImagePattern(process.env.NEXT_PUBLIC_BUS_IMAGE_ORIGIN, process.env.NODE_ENV);

const nextConfig: NextConfig = {
  images: {
    remotePatterns: [busImages.remotePattern],
    // The store serves photos with max-age=3600; a replace gets a new url.
    minimumCacheTTL: 3600,
    // The optimizer refuses private addresses unless allowed: a local store, never in production.
    ...(busImages.allowLocalIP ? { dangerouslyAllowLocalIP: true } : {}),
  },
};

// Next.js requires this config as a default export (framework file carve-out).
export default withNextIntl(nextConfig);
