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
import { useAddHomeStation, useRemoveHomeStation, useStations } from "../api/use-staff";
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
  const change = checked === home ? null : checked ? "adding" : "removing";
  return (
    <li data-testid="station-picker-row" className="border-b border-line last:border-b-0">
      {/* The whole row is the checkbox's label, so a tap anywhere on it ticks. */}
      <label
        className={cn(
          "flex min-h-12 items-center gap-3 px-3.5 py-1 text-lead has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-brand",
          disabled ? "cursor-not-allowed text-muted" : "cursor-pointer hover:bg-page",
          change === "adding" && "bg-brand-subtle/50 hover:bg-brand-subtle/70",
          change === "removing" && "bg-danger-subtle hover:bg-danger-subtle",
        )}
      >
        <input
          type="checkbox"
          className="sr-only"
          checked={checked}
          disabled={disabled}
          onChange={onToggle}
        />
        <CheckBox checked={checked} />
        <span className="min-w-0 flex-1">{label}</span>
        {change ? (
          <span
            className={cn(
              "text-caption font-semibold",
              change === "adding" ? "text-brand" : "text-danger",
            )}
          >
            {t(change)}
          </span>
        ) : home ? (
          <span className="text-caption text-muted">{t("current")}</span>
        ) : null}
      </label>
    </li>
  );
}

/**
 * S3 (desktop modal) / full-height sheet on mobile: the staff member's home
 * stations as ticks. Ticking adds, unticking removes; nothing is written until
 * "บันทึก", which applies the changes one call at a time and closes. The ticks
 * survive a new search. A failure keeps the dialog open; what was applied has
 * already reached the member, so only what is left still shows as a change.
 */
export function EditStationsDialog({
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
  const remove = useRemoveHomeStation(member.id);
  const home = new Set(member.homeStations.map((h) => h.station.id));
  const [query, setQuery] = useState("");
  const [chosen, setChosen] = useState<ReadonlySet<string>>(() => new Set(home));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<WriteErrorView | null>(null);
  const inactive = member.status === "inactive";

  const toAdd = [...chosen].filter((id) => !home.has(id));
  const toRemove = [...home].filter((id) => !chosen.has(id));
  const changes = toAdd.length + toRemove.length;

  const toggle = (id: string) => {
    setChosen((ids) => {
      const next = new Set(ids);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const submit = async () => {
    if (saving || changes === 0) return;
    setError(null);
    setSaving(true);
    let failure: WriteErrorView | null = null;
    // One at a time: the API changes one station per call and locks the staff row.
    const steps = [
      ...toRemove.map((id) => () => remove.mutateAsync(id)),
      ...toAdd.map((id) => () => add.mutateAsync(id)),
    ];
    for (const step of steps) {
      try {
        await step();
      } catch (raw) {
        failure ??= writeErrorView(parseApiError(raw));
      }
    }
    setSaving(false);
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
      testId="edit-stations-dialog"
      className="open:flex open:flex-col max-lg:h-[92dvh] lg:h-[min(46rem,calc(100dvh-4rem))] lg:w-140"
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
          <ul
            aria-label={t("listLabel")}
            className="min-h-0 flex-1 overflow-y-auto overscroll-contain rounded-xl border border-line"
          >
            {shown.map((station) => (
              <StationRow
                key={station.id}
                station={station}
                locale={locale}
                home={home.has(station.id)}
                checked={chosen.has(station.id)}
                disabled={inactive || saving}
                onToggle={() => {
                  toggle(station.id);
                }}
              />
            ))}
          </ul>
        )}
      </div>
      {toRemove.length > 0 ? (
        <p data-testid="station-picker-remove-note" className="text-caption text-danger">
          {t("removeNote", { name: member.name })}
        </p>
      ) : null}
      <div className="flex flex-none flex-col gap-2.5 lg:flex-row lg:items-center">
        <span
          aria-live="polite"
          data-testid="station-picker-summary"
          className="text-sm text-muted max-lg:text-center lg:mr-auto"
        >
          {changes === 0
            ? t("noChanges")
            : [
                toAdd.length > 0 ? t("summaryAdd", { count: toAdd.length }) : null,
                toRemove.length > 0 ? t("summaryRemove", { count: toRemove.length }) : null,
              ]
                .filter(Boolean)
                .join(" · ")}
        </span>
        <div className={DIALOG_ACTIONS}>
          <Button
            size="lg"
            data-testid="station-picker-save"
            disabled={changes === 0 || saving}
            aria-busy={saving}
            onClick={() => void submit()}
          >
            {saving ? <Spinner /> : null}
            {t("save")}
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
