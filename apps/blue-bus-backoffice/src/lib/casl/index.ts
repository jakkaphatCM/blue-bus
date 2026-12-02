// Client-safe barrel. getServerAbility lives in "@/lib/casl/server".
export type { Actions, AppAbility, Role, Subjects } from "./types";
export { defineEmptyRules, defineRulesFor } from "./rules";
export { createAbilityFor, createEmptyAbility } from "./ability";
export { AbilityProvider, useAbility } from "./ability-provider";
