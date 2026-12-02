import { useMutation } from "@tanstack/react-query";
import { api } from "@/service/api";
import type { ForgotInput, ResetInput } from "../utils/schemas";

const AUTH_PATH = "/api/v1/auth";

// Both endpoints are anonymous. `skipAuth` keeps a signed-in visitor's token
// off the request and stops a 4xx from being read as an expired session.

/** 202 whether or not the email has an account (never reveals existence). */
export async function forgotPasswordRequest(input: ForgotInput): Promise<void> {
  await api.post(`${AUTH_PATH}/forgot-password`, input, { skipAuth: true });
}

export async function resetPasswordRequest(input: ResetInput & { token: string }): Promise<void> {
  await api.post(`${AUTH_PATH}/reset-password`, input, { skipAuth: true });
}

// No query cache to invalidate: neither call changes data the client reads.
export function useForgotPassword() {
  return useMutation({ mutationFn: forgotPasswordRequest });
}

export function useResetPassword() {
  return useMutation({ mutationFn: resetPasswordRequest });
}
