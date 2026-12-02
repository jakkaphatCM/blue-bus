// Server-only: pulls auth() into the module graph. Never import this from a
// client component (the `server-only` package is not in the workspace, so
// this rule is enforced by convention). Import it as "@/lib/casl/server".
import { isBackofficeSession } from "@/features/auth/server";
import { currentSession } from "@/lib/session";
import { createAbilityFor, createEmptyAbility } from "./ability";
import type { AppAbility } from "./types";

export async function getServerAbility(): Promise<AppAbility> {
  const session = await currentSession();
  if (!isBackofficeSession(session)) return createEmptyAbility();
  return createAbilityFor({ role: session.user.role });
}
