"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import {
  formatDateTime,
  formatDepartureTime,
  formatTime,
  formatTripDate,
  type Locale,
} from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useStaffTrips, useUnassignTrip } from "../api/use-staff";
import type { StaffMember, StaffTripScope, TripAssignment } from "../types";
import { AddTripDialog } from "./add-trip-dialog";
import { ConfirmRemoveDialog } from "./confirm-remove-dialog";
import { Note } from "./note";

const SCOPES: readonly StaffTripScope[] = ["upcoming", "past"];

function scopeHref(staffId: string, scope: StaffTripScope): string {
  const base = `/admin/staff/${encodeURIComponent(staffId)}`;
  return scope === "upcoming" ? base : `${base}?scope=past`;
}

function ScopeTabs({
  member,
  active,
  className,
}: {
  member: StaffMember;
  active: StaffTripScope;
  className?: string;
}) {
  const t = useTranslations("staff.trips");
  return (
    <nav
      aria-label={t("scopeLabel")}
      className={cn("flex gap-1 rounded-xl bg-divider/60 p-1", className)}
    >
      {SCOPES.map((scope) => (
        <Link
          key={scope}
          href={scopeHref(member.id, scope)}
          scroll={false}
          replace
          aria-current={scope === active ? "page" : undefined}
          data-testid={`trips-tab-${scope}`}
          className={cn(
            "flex min-h-10 flex-1 items-center justify-center gap-1.5 rounded-lg px-3.5 text-lead font-semibold whitespace-nowrap no-underline hover:no-underline",
            scope === active ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
          )}
        >
          {t(scope)}
          {/* The count leaves out cancelled trips (they stay listed so they can be removed). */}
          {scope === "upcoming" && member.upcomingTrips > 0 ? (
            <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-brand px-1.5 text-xs text-brand-foreground tabular-nums">
              {member.upcomingTrips}
            </span>
          ) : null}
        </Link>
      ))}
    </nav>
  );
}

function CancelledBadge() {
  const t = useTranslations("staff.trips");
  return (
    <span className="inline-flex items-center rounded-full border border-divider bg-[#f1f5f9] px-2 py-0.5 text-xs font-semibold whitespace-nowrap text-muted">
      {t("cancelled")}
    </span>
  );
}

function TripRow({
  assignment,
  locale,
  onRemove,
}: {
  assignment: TripAssignment;
  locale: Locale;
  onRemove: () => void;
}) {
  const t = useTranslations("staff.trips");
  const { trip } = assignment;
  const cancelled = trip.status === "cancelled";
  const time = formatTime(trip.departureAt);
  const arrival = formatTime(trip.arrivalAt);
  const route = routeLabel(trip.origin, trip.destination, locale);
  const bus = t("bus", { plate: trip.busPlate });
  const removeButton = (
    <Button
      intent="danger-outline"
      size="sm"
      data-testid="trip-remove"
      aria-label={t("removeLabel", { time: formatDepartureTime(trip.departureAt, locale), route })}
      onClick={onRemove}
    >
      {t("remove")}
    </Button>
  );
  return (
    <li
      data-testid="staff-trip"
      data-status={trip.status}
      // One element for both layouts (one remove button): a card below md (S9),
      // a row of the bordered list from md (S2).
      className={cn(
        "flex flex-col gap-2 rounded-card border border-line px-4 py-3.5",
        "md:flex-row md:items-center md:gap-3.5 md:rounded-none md:border-0 md:border-b md:bg-transparent md:last:border-b-0",
        cancelled ? "bg-[#fafbfc]" : "bg-surface",
      )}
    >
      <div
        className={cn(
          "w-37.5 flex-none text-sm leading-snug tabular-nums max-md:hidden",
          cancelled && "text-muted",
        )}
      >
        <b className="text-lead">{formatTripDate(trip.departureAt, locale)}</b>
        <br />
        {time} → {arrival}
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-2 leading-snug md:gap-0.5">
        <span className={cn("text-lead font-semibold", cancelled && "text-muted")}>{route}</span>
        <span className="text-sm text-muted tabular-nums md:hidden">
          {formatDepartureTime(trip.departureAt, locale)} → {arrival} · {bus}
        </span>
        <span className="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-caption text-muted max-md:hidden">
          <span>{bus}</span>
          {cancelled ? (
            <>
              <span aria-hidden="true">·</span>
              <CancelledBadge />
              <span aria-hidden="true">·</span>
              <span>{t("cancelledAfter")}</span>
            </>
          ) : assignment.assignedBy ? (
            <>
              <span aria-hidden="true">·</span>
              <span>
                {t("assignedBy", {
                  name: assignment.assignedBy,
                  at: formatDateTime(assignment.assignedAt, locale),
                })}
              </span>
            </>
          ) : null}
        </span>
      </div>
      <div className="flex flex-none items-center justify-between gap-3">
        {cancelled ? (
          <span className="md:hidden">
            <CancelledBadge />
          </span>
        ) : (
          <span className="md:hidden" />
        )}
        {removeButton}
      </div>
    </li>
  );
}

/** "เที่ยวที่มอบหมายเพิ่ม" (S2, S9): upcoming/past tabs, rows with "ถอน", "+ เพิ่มเที่ยว". */
export function StaffTrips({ member, scope }: { member: StaffMember; scope: StaffTripScope }) {
  const t = useTranslations("staff.trips");
  const tStaff = useTranslations("staff");
  const locale = useLocale() as Locale;
  const headingId = useId();
  const query = useStaffTrips(member.id, scope);
  const unassign = useUnassignTrip(member.id);
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<TripAssignment | null>(null);
  const inactive = member.status === "inactive";
  const items = query.data?.pages.flatMap((page) => page.items) ?? [];

  return (
    <section aria-labelledby={headingId} data-testid="staff-trips" className="flex flex-col gap-3">
      {/* Below md the tabs go full width under the title and button (S9); from md
          they sit next to the title (S2). One set of tabs either way. */}
      <div className="grid grid-cols-[1fr_auto] items-center gap-3 md:flex md:gap-4">
        <h2 id={headingId} className="text-base font-semibold md:text-lg">
          {t("title")}
        </h2>
        <ScopeTabs
          member={member}
          active={scope}
          className="max-md:col-span-2 max-md:row-start-2"
        />
        <Button
          intent="outline"
          size="sm"
          data-testid="trips-add"
          aria-label={t("addLabel")}
          disabled={inactive}
          className="max-md:col-start-2 max-md:row-start-1 md:ml-auto"
          onClick={() => {
            setAdding(true);
          }}
        >
          <span className="max-md:hidden">{t("add")}</span>
          <span className="md:hidden">{t("addShort")}</span>
        </Button>
      </div>
      <p className="text-caption leading-normal text-muted">{t("hint")}</p>
      <div aria-live="polite" aria-busy={query.isPending} className="flex flex-col gap-3">
        {query.isPending ? (
          <div
            aria-hidden="true"
            className="h-24 animate-pulse rounded-card border border-line bg-surface"
          />
        ) : null}
        {query.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{tStaff("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                onClick={() =>
                  void (query.isFetchNextPageError ? query.fetchNextPage() : query.refetch())
                }
              >
                {tStaff("retry")}
              </Button>
            </div>
          </Alert>
        ) : null}
        {query.data && items.length === 0 ? (
          <Note testId="staff-trips-empty">
            {scope === "upcoming" ? t("emptyUpcoming") : t("emptyPast")}
          </Note>
        ) : null}
        {items.length > 0 ? (
          <ul className="flex flex-col max-md:gap-3 md:overflow-hidden md:rounded-card md:border md:border-line md:bg-surface">
            {items.map((assignment) => (
              <TripRow
                key={assignment.trip.id}
                assignment={assignment}
                locale={locale}
                onRemove={() => {
                  setRemoving(assignment);
                }}
              />
            ))}
          </ul>
        ) : null}
        {query.hasNextPage ? (
          <Button
            intent="outline"
            className="self-center"
            disabled={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
          >
            {t("loadMore")}
          </Button>
        ) : null}
      </div>

      {adding ? (
        <AddTripDialog
          member={member}
          onClose={() => {
            setAdding(false);
          }}
        />
      ) : null}
      {removing ? (
        <ConfirmRemoveDialog
          testId="remove-trip-dialog"
          title={t("removeTitle", { name: member.name })}
          body={t("removeLine", {
            date: formatTripDate(removing.trip.departureAt, locale),
            time: formatTime(removing.trip.departureAt),
            route: routeLabel(removing.trip.origin, removing.trip.destination, locale),
          })}
          hint={t("removeBody")}
          onConfirm={() => unassign.mutateAsync(removing.trip.id)}
          onClose={() => {
            setRemoving(null);
          }}
        />
      ) : null}
    </section>
  );
}
