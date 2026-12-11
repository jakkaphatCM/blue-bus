"use client";

import { useTranslations } from "next-intl";
import type { TimelineActor } from "../types";

const ROLES = ["admin", "staff", "customer"] as const;

/** "ปรีชา (Admin)" for a person, "ระบบ" for the system, "ไม่ทราบ" for unknown. */
export function useActorLabel(): (actor: TimelineActor) => string {
  const t = useTranslations("bookings.detail.actor");
  return (actor) => {
    if (actor.kind === "system") return t("system");
    if (actor.kind !== "person" || actor.name === "") return t("unknown");
    const role = ROLES.find((r) => r === actor.role);
    return role ? t("person", { name: actor.name, role: t(`role.${role}`) }) : actor.name;
  };
}
