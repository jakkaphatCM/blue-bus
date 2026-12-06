"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { ModalDialog } from "@/components/modal-dialog";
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
  pending,
  disabled,
  onAdd,
}: {
  station: StationOption;
  locale: Locale;
  home: boolean;
  pending: boolean;
  disabled: boolean;
  onAdd: () => void;
}) {
  const t = useTranslations("staff.stationPicker");
  const label = stationLabel(station, locale);
  return (
    <li
      data-testid="station-picker-row"
      className={cn(
        "flex min-h-12 items-center gap-3 border-b border-line px-3.5 py-1 text-lead last:border-b-0",
        home && "text-muted",
      )}
    >
      <CheckBox checked={home} />
      <span className="min-w-0 flex-1">{label}</span>
      {home ? (
        <span className="text-caption">{t("alreadyHome")}</span>
      ) : (
        <Button
          intent="outline"
          size="sm"
          disabled={pending || disabled}
          aria-busy={pending}
          aria-label={t("addLabel", { station: label })}
          onClick={onAdd}
        >
          {pending ? <Spinner /> : null}
          {t("add")}
        </Button>
      )}
    </li>
  );
}

/** S3 (desktop modal) / full-height sheet on mobile: add home stations; stays open. */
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
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const [error, setError] = useState<WriteErrorView | null>(null);
  const home = new Set(member.homeStations.map((h) => h.station.id));

  const onAdd = async (station: StationOption) => {
    setError(null);
    setPendingIds((ids) => new Set(ids).add(station.id));
    try {
      await add.mutateAsync(station.id);
    } catch (raw) {
      const view = writeErrorView(parseApiError(raw));
      setError(view);
      // A deactivated station must drop out of the list too.
      if (view.kind === "code" && view.refreshed) void stations.refetch();
    } finally {
      setPendingIds((ids) => {
        const next = new Set(ids);
        next.delete(station.id);
        return next;
      });
    }
  };

  // Alphabetical by label (province first), as the mockup lists them.
  const shown = stations.data
    ? [...filterStations(stations.data, query, locale)].sort((a, b) =>
        stationLabel(a, locale).localeCompare(stationLabel(b, locale), locale),
      )
    : [];

  return (
    <ModalDialog
      busy={pendingIds.size > 0}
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
          <ul className="min-h-0 overflow-y-auto rounded-xl border border-line">
            {shown.map((station) => (
              <StationRow
                key={station.id}
                station={station}
                locale={locale}
                home={home.has(station.id)}
                pending={pendingIds.has(station.id)}
                disabled={member.status === "inactive"}
                onAdd={() => void onAdd(station)}
              />
            ))}
          </ul>
        )}
      </div>
      <Button
        intent="outline"
        size="lg"
        data-testid="station-picker-done"
        className="mt-auto lg:mt-1 lg:self-end"
        onClick={onClose}
      >
        {t("done")}
      </Button>
    </ModalDialog>
  );
}
