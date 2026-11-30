import { type ReactNode } from "react";
import { Providers } from "./providers";
import "./globals.css";

export const metadata = {
  title: "Blue Bus",
  description: "จองตั๋วรถโดยสารออนไลน์",
};

export function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="th">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}

// Next.js requires route files as default exports — the one sanctioned
// exception to the named-exports rule (see eslint.config.js carve-out).
export default RootLayout;
