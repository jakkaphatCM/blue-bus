import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { AdminTrip, BusType } from "../types";
import { splitPlate } from "../utils/bus-label";
import { statusChipOf, type StatusChip } from "../utils/trip-list";

const STATUS_TONE: Record<StatusChip, string> = {
  scheduled: "border-success-border bg-success-subtle text-success-foreground",
  closed: "border-warn-border bg-warn-subtle text-warn-foreground",
  departed: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  completed: "border-divider bg-surface-sunken text-ink-soft",
  cancelled: "border-divider bg-surface-sunken text-muted",
};

/** "ตามกำหนด" / "ปิดจอง" / "ออกแล้ว" / "เสร็จสิ้น" / "ยกเลิกแล้ว". */
export function StatusBadge({ trip }: { trip: Pick<AdminTrip, "status" | "bookingOpen"> }) {
  const t = useTranslations("trips.list.status");
  const chip = statusChipOf(trip);
  return (
    <span
      data-testid="trip-status"
      data-status={chip}
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        STATUS_TONE[chip],
      )}
    >
      {t(chip)}
    </span>
  );
}

/** Where the trip came from: a timetable slot, or created by hand. */
export function SourceBadge({ scheduleId }: { scheduleId: string | null }) {
  const t = useTranslations("trips.list.source");
  const fromSchedule = scheduleId !== null;
  return (
    <span
      data-testid="trip-source"
      data-source={fromSchedule ? "schedule" : "manual"}
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-px text-xs font-semibold whitespace-nowrap",
        fromSchedule
          ? "border-brand/25 bg-brand-subtle text-brand-subtle-foreground"
          : "border-divider bg-surface-sunken text-ink-soft",
      )}
    >
      {t(fromSchedule ? "schedule" : "manual")}
    </span>
  );
}

/** "+1 วัน" next to an arrival on the day after departure. */
export function NextDayTag() {
  const t = useTranslations("trips.list");
  return <span className="text-xs font-semibold text-muted">{t("nextDay")}</span>;
}

/** The full plate (number bold, province smaller); the type is listed under it when known. */
export function PlateCell({
  plate,
  type,
  typeLabel,
}: {
  plate: string;
  type: BusType | undefined;
  typeLabel: string | undefined;
}) {
  const { number, province } = splitPlate(plate);
  return (
    <span className="flex flex-col leading-snug">
      <span>
        <b className="font-bold">{number}</b>
        {province ? <span className="ml-1 text-xs text-faint">{province}</span> : null}
      </span>
      {type && typeLabel ? <span className="text-caption text-muted">{typeLabel}</span> : null}
    </span>
  );
}
