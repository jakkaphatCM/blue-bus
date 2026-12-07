import type { RawRuleOf } from "@casl/ability";
import type { AppAbility, Role } from "./types";

type Rules = RawRuleOf<AppAbility>[];

// The only place permissions are defined (README permission matrix).
// Staff presets (Checker/Supervisor) arrive later with STF-05.
export function defineRulesFor(user: { role: Role }): Rules {
  switch (user.role) {
    case "admin":
      return [
        { action: "read", subject: "AdminArea" },
        {
          action: "manage",
          subject: [
            "Bus",
            "Route",
            "Station",
            "Schedule",
            "Trip",
            "TripStatus",
            "Booking",
            "CancellationRequest",
            "Staff",
          ],
        },
        { action: "read", subject: "Manifest" },
      ];
    case "staff":
      return [
        { action: "read", subject: "StaffArea" },
        { action: "read", subject: ["Trip", "Manifest"] },
        { action: "update", subject: "TripStatus" },
        { action: "manage", subject: "CheckIn" },
      ];
    default:
      return defineEmptyRules();
  }
}

export function defineEmptyRules(): Rules {
  return [];
}
