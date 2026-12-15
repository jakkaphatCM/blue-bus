// Public barrel for pages and layouts. Server-only code (src/auth.ts,
// src/proxy.ts) imports ./server instead, which has no React components.
export * from "./server";
export { LoginForm } from "./components/login-form";
export { RegisterForm } from "./components/register-form";
export { ForgotPasswordForm } from "./components/forgot-password-form";
export { ResetPasswordForm } from "./components/reset-password-form";
export { UserMenu } from "./components/user-menu";
export { AccountSummary } from "./components/account-summary";
export { AuthShell } from "./components/auth-shell";
export { loginQueryNotice, type LoginNotice } from "@/lib/error-messages";
export { useForgotPassword } from "./api/password-reset";
