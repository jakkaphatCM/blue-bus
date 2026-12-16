import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useSession } from "next-auth/react";
import type { AuthUser } from "@/features/auth/server";
import type { Locale } from "@/i18n/locales";
import { api } from "@/service/api";
import type { PasswordInput, ProfileInput } from "../types";

/** Success envelope of the `auth.user` endpoints. */
interface UserEnvelope {
  apiVersion: string;
  data: { kind: "auth.user"; item: AuthUser };
}

const ME_PATH = "/api/v1/auth/me";

/** Keyed by user id so one account's cached profile never serves another sign-in. */
export const meQueryKey = (userId: string) => ["auth", "me", userId] as const;

export async function fetchMe(): Promise<AuthUser> {
  const res = await api.get<UserEnvelope>(ME_PATH);
  return res.data.data.item;
}

export async function updateProfileRequest(input: ProfileInput): Promise<AuthUser> {
  const res = await api.patch<UserEnvelope>(ME_PATH, input);
  return res.data.data.item;
}

export async function setLanguageRequest(language: Locale): Promise<AuthUser> {
  const res = await api.put<UserEnvelope>(`${ME_PATH}/language`, { language });
  return res.data.data.item;
}

export async function changePasswordRequest(input: PasswordInput): Promise<AuthUser> {
  const res = await api.post<UserEnvelope>(`${ME_PATH}/password`, input);
  return res.data.data.item;
}

/** The signed-in user from the API (always fresh, unlike the session copy). */
export function useMe(options: { enabled?: boolean } = {}) {
  const { data } = useSession();
  const userId = data?.user.id ?? "";
  return useQuery({
    queryKey: meQueryKey(userId),
    queryFn: fetchMe,
    enabled: (options.enabled ?? true) && userId !== "",
  });
}

export function useUpdateProfile() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: updateProfileRequest,
    onSuccess: (user) => queryClient.setQueryData(meQueryKey(user.id), user),
  });
}

export function useChangePassword() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: changePasswordRequest,
    onSuccess: (user) => queryClient.setQueryData(meQueryKey(user.id), user),
  });
}

export function useSetLanguage() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: setLanguageRequest,
    // Same scope id = run one at a time in call order, so the last click wins.
    scope: { id: "auth.me.language" },
    onSuccess: (user) => queryClient.setQueryData(meQueryKey(user.id), user),
  });
}
