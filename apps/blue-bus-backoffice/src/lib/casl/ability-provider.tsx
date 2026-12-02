"use client";

import { createContext, useContext, useMemo, type ReactNode } from "react";
import type { RawRuleOf } from "@casl/ability";
import { createMongoAbility } from "@casl/ability";
import { createEmptyAbility } from "./ability";
import type { AppAbility } from "./types";

const AbilityContext = createContext<AppAbility | null>(null);

export function AbilityProvider({
  rules,
  children,
}: {
  rules: RawRuleOf<AppAbility>[];
  children: ReactNode;
}) {
  const ability = useMemo(() => createMongoAbility<AppAbility>(rules), [rules]);
  return <AbilityContext.Provider value={ability}>{children}</AbilityContext.Provider>;
}

export function useAbility(): AppAbility {
  const ability = useContext(AbilityContext);
  // Outside a provider, behave as signed out: nothing is permitted.
  return useMemo(() => ability ?? createEmptyAbility(), [ability]);
}
