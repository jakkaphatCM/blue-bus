"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { DIALOG_ACTIONS, ModalDialog } from "@/components/modal-dialog";
import { TextField } from "@/components/text-field";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { stationLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useAddHomeStation, useStations } from "../api/use-staff";
import type { StaffMember, StationOption } from "../types";
import { filterStations, writeErrorView, type WriteErrorView } from "../utils/staff";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

function CheckBox({ checked }: { checked: boolean }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "flex size-4.5 flex-none items-center justify-center rounded-[5px] border-2",
        checked ? "border-brand bg-brand text-brand-foreground" : "border-line-strong",
      )}
    >
      {checked ? (
        <svg
          viewBox="0 0 24 24"
          className="size-3"
          fill="none"
          stroke="currentColor"
          strokeWidth="4"
        >
          <path d="M5 12.5l4.5 4.5L19 7.5" />
        </svg>
      ) : null}
    </span>
  );
}

function StationRow({
  station,
  locale,
  home,
  checked,
  disabled,
  onToggle,
}: {
  station: StationOption;
  locale: Locale;
  home: boolean;
  checked: boolean;
  disabled: boolean;
  onToggle: () => void;
}) {
  const t = useTranslations("staff.stationPicker");
  const label = stationLabel(station, locale);
  const locked = home || disabled;
  return (
    <li data-testid="station-picker-row" className="border-b border-line last:border-b-0">
      {/* The whole row is the checkbox's label, so a tap anywhere on it ticks. */}
      <label
        className={cn(
          "flex min-h-12 items-center gap-3 px-3.5 py-1 text-lead has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-brand",
          locked ? "cursor-not-allowed text-muted" : "cursor-pointer hover:bg-page",
          checked && !home && "bg-brand-subtle/50 hover:bg-brand-subtle/70",
        )}
      >
        <input
          type="checkbox"
          className="sr-only"
          checked={home || checked}
          disabled={locked}
          onChange={onToggle}
        />
        <CheckBox checked={home || checked} />
        <span className="min-w-0 flex-1">{label}</span>
        {home ? <span className="text-caption">{t("alreadyHome")}</span> : null}
      </label>
    </li>
  );
}

/**
 * S3 (desktop modal) / full-height sheet on mobile: tick any number of
 * stations (the ticks survive a new search), then "เพิ่ม N สถานี" adds them
 * one by one and closes. A failure keeps the dialog open with the stations
 * that were not added still ticked. Current home stations show ticked and
 * locked; removing one stays on the card, behind its confirmation.
 */
export function AddStationDialog({
  member,
  onClose,
}: {
  member: StaffMember;
  onClose: () => void;
}) {
  const t = useTranslations("staff.stationPicker");
  const tStaff = useTranslations("staff");
  const locale = useLocale() as Locale;
  const titleId = useId();
  const searchRef = useRef<HTMLInputElement>(null);
  const stations = useStations(true);
  const add = useAddHomeStation(member.id);
  const [query, setQuery] = useState("");
  const [chosen, setChosen] = useState<ReadonlySet<string>>(new Set());
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<WriteErrorView | null>(null);
  const home = new Set(member.homeStations.map((h) => h.station.id));
  const inactive = member.status === "inactive";

  const toggle = (id: string) => {
    setChosen((ids) => {
      const next = new Set(ids);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const submit = async () => {
    if (saving || chosen.size === 0) return;
    setError(null);
    setSaving(true);
    const left = new Set(chosen);
    let failure: WriteErrorView | null = null;
    // One at a time: the API adds one station per call and locks the staff row.
    for (const id of chosen) {
      try {
        await add.mutateAsync(id);
        left.delete(id);
      } catch (raw) {
        failure ??= writeErrorView(parseApiError(raw));
      }
    }
    setSaving(false);
    setChosen(left);
    if (!failure) {
      onClose();
      return;
    }
    setError(failure);
    // A deactivated station must drop out of the list too.
    if (failure.kind === "code" && failure.refreshed) void stations.refetch();
  };

  // Alphabetical by label (province first), as the mockup lists them.
  const shown = stations.data
    ? [...filterStations(stations.data, query, locale)].sort((a, b) =>
        stationLabel(a, locale).localeCompare(stationLabel(b, locale), locale),
      )
    : [];

  return (
    <ModalDialog
      busy={saving}
      onClose={onClose}
      initialFocusRef={searchRef}
      labelledBy={titleId}
      testId="add-station-dialog"
      className="open:flex open:flex-col max-lg:h-[92dvh] lg:w-140"
    >
      <h2 id={titleId} className="text-lg font-bold">
        {t("title", { name: member.name })}
      </h2>
      <TextField
        ref={searchRef}
        id="station-picker-search"
        field="search"
        type="search"
        label={t("search")}
        placeholder={t("placeholder")}
        autoComplete="off"
        value={query}
        onChange={(event) => {
          setQuery(event.target.value);
        }}
      />
      {error ? (
        <WriteErrorAlert view={error} locale={locale} testId="station-picker-error" />
      ) : null}
      <div aria-busy={stations.isPending} className="flex min-h-0 flex-1 flex-col">
        {stations.isPending ? (
          <div aria-hidden="true" className="h-48 animate-pulse rounded-xl border border-line" />
        ) : stations.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button intent="outline" size="sm" onClick={() => void stations.refetch()}>
                {tStaff("retry")}
              </Button>
            </div>
          </Alert>
        ) : shown.length === 0 ? (
          <p className="rounded-xl border border-line px-3.5 py-6 text-center text-sm text-muted">
            {t("empty")}
          </p>
        ) : (
          <fieldset disabled={saving} className="flex min-h-0 min-w-0 flex-col">
            <legend className="sr-only">{t("legend")}</legend>
            <ul className="min-h-0 overflow-y-auto rounded-xl border border-line">
              {shown.map((station) => (
                <StationRow
                  key={station.id}
                  station={station}
                  locale={locale}
                  home={home.has(station.id)}
                  checked={chosen.has(station.id)}
                  disabled={inactive}
                  onToggle={() => {
                    toggle(station.id);
                  }}
                />
              ))}
            </ul>
          </fieldset>
        )}
      </div>
      <div className="mt-auto flex flex-col gap-2.5 lg:mt-1 lg:flex-row lg:items-center">
        <span
          aria-live="polite"
          data-testid="station-picker-count"
          className="text-sm text-muted max-lg:text-center lg:mr-auto"
        >
          {chosen.size > 0 ? t("selected", { count: chosen.size }) : t("hint")}
        </span>
        <div className={DIALOG_ACTIONS}>
          <Button
            size="lg"
            data-testid="station-picker-submit"
            disabled={chosen.size === 0 || saving}
            aria-busy={saving}
            onClick={() => void submit()}
          >
            {saving ? <Spinner /> : null}
            {chosen.size > 0 ? t("submit", { count: chosen.size }) : t("submitNone")}
          </Button>
          <Button
            intent="outline"
            size="lg"
            data-testid="station-picker-cancel"
            disabled={saving}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </div>
    </ModalDialog>
  );
}
