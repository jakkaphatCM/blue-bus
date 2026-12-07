"use client";

import { useLocale, useTranslations } from "next-intl";
import { errorMessageKey } from "@/features/auth";
import type { ApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { routeLabel, type StationRef } from "@/lib/station-label";
import { conflictParams } from "../utils/schedule-notes";
import { weekdaysLabel } from "../utils/timetable";

export interface SlotText {
  locale: Locale;
  /** "21:00–06:30 ทุกวัน". */
  when: (slot: { departureTime: string; arrivalTime: string; weekdays: number[] }) => string;
  /** "กรุงเทพมหานคร (หมอชิต 2) → เชียงใหม่ (อาเขต) 21:00–06:30 ทุกวัน". */
  full: (slot: {
    origin: StationRef;
    destination: StationRef;
    departureTime: string;
    arrivalTime: string;
    weekdays: number[];
  }) => string;
  /** A failed slot write in words; a 404/409 adds "the list was updated". */
  writeError: (error: ApiError) => string;
}

/** Wording shared by the slot rows, dialogs and the sync panel. */
export function useScheduleText(): SlotText {
  const tRoot = useTranslations();
  const t = useTranslations("trips.schedules");
  const locale = useLocale() as Locale;
  const when: SlotText["when"] = (slot) =>
    `${slot.departureTime}–${slot.arrivalTime} ${weekdaysLabel(slot.weekdays, tRoot)}`;
  const full: SlotText["full"] = (slot) =>
    `${routeLabel(slot.origin, slot.destination, locale)} ${when(slot)}`;
  const writeError: SlotText["writeError"] = (error) => {
    const other = conflictParams(error.fields.find((f) => f.code === "SCHEDULE_BUS_CONFLICT"));
    const message = other
      ? t("conflictText", { slot: full(other) })
      : tRoot(errorMessageKey(error.code));
    return error.status === 404 || error.status === 409 ? t("withRefresh", { message }) : message;
  };
  return { locale, when, full, writeError };
}
