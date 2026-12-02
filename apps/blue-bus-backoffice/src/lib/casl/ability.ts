import { createMongoAbility } from "@casl/ability";
import { defineEmptyRules, defineRulesFor } from "./rules";
import type { AppAbility, Role } from "./types";

export function createAbilityFor(user: { role: Role }): AppAbility {
  return createMongoAbility<AppAbility>(defineRulesFor(user));
}

export function createEmptyAbility(): AppAbility {
  return createMongoAbility<AppAbility>(defineEmptyRules());
}
