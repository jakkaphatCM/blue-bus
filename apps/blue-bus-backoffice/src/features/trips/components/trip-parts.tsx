import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";
import type { AdminTrip, BusType, TripSource } from "../types";
import { splitPlate } from "../utils/bus-label";
import { statusChipOf, type StatusChip as StatusChipKind } from "../utils/trip-list";
import { WarnIcon } from "./icons";

const STATUS_TONE: Record<StatusChipKind, string> = {
  scheduled: "border-success-border bg-success-subtle text-success-foreground",
  closed: "border-warn-border bg-warn-subtle text-warn-foreground",
  departed: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  completed: "border-divider bg-surface-sunken text-ink-soft",
  cancelled: "border-divider bg-surface-sunken text-muted",
};

/** "ตามกำหนด" / "ปิดจอง" / "ออกแล้ว" / "เสร็จสิ้น" / "ยกเลิกแล้ว". */
export function StatusBadge({ trip }: { trip: Pick<AdminTrip, "status" | "bookingOpen"> }) {
  return <StatusChip chip={statusChipOf(trip)} />;
}

/** One status chip as it is; the trip page shows the bare status, booking aside. */
export function StatusChip({ chip }: { chip: StatusChipKind }) {
  const t = useTranslations("trips.list.status");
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

const SOURCE_TONE: Record<TripSource, string> = {
  schedule: "border-divider bg-surface-sunken text-ink-soft",
  manual: "border-divider bg-surface-sunken text-ink-soft",
  override: "border-brand/25 bg-brand-subtle text-brand-subtle-foreground",
};

/**
 * Where the trip came from: a timetable slot, by hand, or a slot trip edited by
 * hand. `long` is the trip page's wording ("จากตารางเดินรถ").
 */
export function SourceBadge({ source, long = false }: { source: TripSource; long?: boolean }) {
  const t = useTranslations(long ? "trips.page.source" : "trips.list.source");
  return (
    <span
      data-testid="trip-source"
      data-source={source}
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-px text-xs font-semibold whitespace-nowrap",
        SOURCE_TONE[source],
      )}
    >
      {t(source)}
    </span>
  );
}

/** "⚠ เลยเวลาออก": still scheduled at or after its departure time. */
export function OverdueChip({ children }: { children: string }) {
  return (
    <span
      data-testid="trip-overdue"
      className="inline-flex items-center gap-1 rounded-full border border-warn-border bg-warn-subtle px-2.5 py-px text-xs font-semibold whitespace-nowrap text-warn-foreground"
    >
      <WarnIcon className="size-3.5" />
      {children}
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

/** A white card of the trip page (the mockup's `.card`). */
export function PageBox({
  testId,
  className,
  children,
}: {
  testId?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section
      data-testid={testId}
      className={cn(
        "flex flex-col rounded-card border border-line bg-surface px-4 py-3.5",
        className,
      )}
    >
      {children}
    </section>
  );
}

/** The small grey label on top of a trip page box ("สถานะ", "การจอง", "ที่นั่ง"). */
export function BoxLabel({ children }: { children: ReactNode }) {
  return <h2 className="text-caption font-normal text-faint">{children}</h2>;
}
