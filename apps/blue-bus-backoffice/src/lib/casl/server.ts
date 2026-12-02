// Server-only: pulls auth() into the module graph. Never import this from a
// client component (the `server-only` package is not in the workspace, so
// this rule is enforced by convention). Import it as "@/lib/casl/server".
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth/server";
import { createAbilityFor, createEmptyAbility } from "./ability";
import type { AppAbility } from "./types";

export async function getServerAbility(): Promise<AppAbility> {
  const session = await auth();
  if (!isSignedIn(session)) return createEmptyAbility();
  return createAbilityFor({ role: session.user.role });
}
