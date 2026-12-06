"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Button } from "@/components/button";
import type { Locale } from "@/lib/format-date";
import { stationLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useRemoveHomeStation } from "../api/use-staff";
import type { HomeStation, StaffMember } from "../types";
import { AddStationDialog } from "./add-station-dialog";
import { ConfirmRemoveDialog } from "./confirm-remove-dialog";

/** "สถานีประจำ" (S2, S9): chips with ✕, "+ เพิ่มสถานี" (disabled for inactive staff, S7). */
export function HomeStationsCard({ member }: { member: StaffMember }) {
  const t = useTranslations("staff.homeStations");
  const locale = useLocale() as Locale;
  const headingId = useId();
  const remove = useRemoveHomeStation(member.id);
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<HomeStation | null>(null);
  const inactive = member.status === "inactive";

  return (
    <section
      aria-labelledby={headingId}
      data-testid="home-stations"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id={headingId} className="text-base font-semibold md:text-lg">
          {t("title")}
        </h2>
        <Button
          size="sm"
          data-testid="home-stations-add"
          aria-label={t("addLabel")}
          disabled={inactive}
          onClick={() => {
            setAdding(true);
          }}
        >
          <span className="max-md:hidden">{t("add")}</span>
          <span className="md:hidden">{t("addShort")}</span>
        </Button>
      </div>
      <p className="-mt-1.5 text-caption leading-normal text-muted">{t("hint")}</p>
      {member.homeStations.length === 0 ? (
        <p
          className={cn(
            "text-sm",
            member.preset === "checker" ? "font-semibold text-warn-foreground" : "text-muted",
          )}
        >
          {t("empty")}
        </p>
      ) : (
        <ul className="flex flex-wrap gap-2">
          {member.homeStations.map((home) => {
            const label = stationLabel(home.station, locale);
            return (
              <li
                key={home.station.id}
                data-testid="home-station-chip"
                className="inline-flex min-h-10 items-center gap-2 rounded-field bg-brand-subtle pr-1.5 pl-3.5 text-sm font-semibold text-brand-subtle-foreground"
              >
                {label}
                <button
                  type="button"
                  aria-label={t("remove", { station: label })}
                  className="inline-flex size-8 items-center justify-center rounded-lg hover:bg-brand/10 focus-visible:outline-2 focus-visible:outline-brand"
                  onClick={() => {
                    setRemoving(home);
                  }}
                >
                  <svg
                    viewBox="0 0 24 24"
                    className="size-4"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2.5"
                    strokeLinecap="round"
                    aria-hidden="true"
                  >
                    <path d="M6 6l12 12M18 6L6 18" />
                  </svg>
                </button>
              </li>
            );
          })}
        </ul>
      )}

      {adding ? (
        <AddStationDialog
          member={member}
          onClose={() => {
            setAdding(false);
          }}
        />
      ) : null}
      {removing ? (
        <ConfirmRemoveDialog
          testId="remove-station-dialog"
          title={t("removeTitle", { station: stationLabel(removing.station, locale) })}
          body={t("removeBody", { name: member.name })}
          onConfirm={() => remove.mutateAsync(removing.station.id)}
          onClose={() => {
            setRemoving(null);
          }}
        />
      ) : null}
    </section>
  );
}
