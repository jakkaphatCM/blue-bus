import type { DefaultSession } from "next-auth";

// Session/JWT augmentation: the backend access token rides on the Auth.js
// session (see src/auth.ts). Extend here when the app adds roles/permissions.
declare module "next-auth" {
  interface Session {
    accessToken?: string;
    user: DefaultSession["user"];
  }

  interface User {
    accessToken?: string;
  }
}

declare module "next-auth/jwt" {
  interface JWT {
    accessToken?: string;
  }
}
