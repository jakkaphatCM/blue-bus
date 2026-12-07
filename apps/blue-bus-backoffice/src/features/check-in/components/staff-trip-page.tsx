"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState, type SyntheticEvent } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { errorMessageKey } from "@/features/auth";
import {
  departAvailableAt,
  primaryStep,
  undoStep,
  useSetStatus,
  type TripStatus,
} from "@/features/trips";
import { parseApiError } from "@/lib/api-error";
import { useAbility } from "@/lib/casl";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import { useCheckIn, useCheckInHistory, useManifest } from "../api/use-check-in";
import type { CheckInVerdict, Manifest, ManifestRow } from "../types";
import { checkInWindow, remaining, type CheckInWindow } from "../utils/manifest";
import { controlsFor, isReference, rowVerdict } from "../utils/page";
import { verdictTone } from "../utils/verdict";
import { CheckInSummary } from "./check-in-summary";
import { HistoryList } from "./history-list";
import { LookupDialog } from "./lookup-dialog";
import { ManifestList } from "./manifest-list";
import { VerdictCard } from "./verdict-card";

const STATUS_TONE: Record<TripStatus, string> = {
  scheduled: "border-success-border bg-success-subtle text-success-foreground",
  departed: "border-brand/30 bg-brand-subtle text-brand-subtle-foreground",
  completed: "border-divider bg-surface-sunken text-ink-soft",
  cancelled: "border-danger-border bg-danger-subtle text-danger-foreground",
};

const CHIP =
  "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold";

type Tab = "manifest" | "history";

function Skeleton() {
  return (
    <div aria-hidden="true" data-testid="staff-trip-loading" className="flex flex-col gap-2.5">
      <div className="h-20 animate-pulse rounded-card border border-line bg-surface" />
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

function BackLink() {
  const t = useTranslations("staffTrips");
  return (
    <Link
      href="/staff"
      data-testid="staff-trip-back"
      className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline md:min-h-0"
    >
      ‹ {t("title")}
    </Link>
  );
}

/** The Staff home row's next-status button and undo, for this one trip. */
function StepControl({ tripId, manifest }: { tripId: string; manifest: Manifest }) {
  const t = useTranslations("staffTrips");
  const tRoot = useTranslations();
  const ability = useAbility();
  const move = useSetStatus(tripId);
  if (!ability.can("update", "TripStatus")) return null;

  const view = { status: manifest.trip.status, allowedSteps: manifest.allowedSteps };
  const next = primaryStep(view);
  const undo = undoStep(view);
  const waiting = next === null && view.status === "scheduled";
  const step = next ?? (waiting ? "departed" : null);
  const failure = move.error ? parseApiError(move.error) : null;
  const failureText = failure
    ? failure.status === 404
      ? t("gone")
      : tRoot(errorMessageKey(failure.code))
    : null;
  if (step === null && undo === null) return null;

  return (
    <div className="flex flex-col items-start gap-1.5 md:items-end">
      {step !== null ? (
        <Button
          size="sm"
          data-testid="staff-trip-step"
          disabled={waiting || move.isPending}
          aria-busy={move.isPending}
          onClick={() => {
            move.mutate(step);
          }}
        >
          {waiting
            ? t("stepWaiting", {
                time: departAvailableAt({ departureAt: manifest.trip.departureAt }),
              })
            : t(`step.${step}`)}
        </Button>
      ) : null}
      {undo !== null ? (
        <button
          type="button"
          data-testid="staff-trip-undo"
          disabled={move.isPending}
          aria-label={t(`undo.${undo}`)}
          onClick={() => {
            move.mutate(undo);
          }}
          className="inline-flex min-h-touch items-center gap-1 text-caption font-semibold text-brand hover:underline disabled:opacity-60 md:min-h-0"
        >
          <span aria-hidden="true">↶</span>
          {t(`undo.${undo}`)}
        </button>
      ) : null}
      {failureText ? (
        <Alert tone="error" data-testid="staff-trip-step-error">
          {failureText}
        </Alert>
      ) : null}
    </div>
  );
}

function WindowChip({ window, opensAt }: { window: CheckInWindow; opensAt: string }) {
  const t = useTranslations("checkIn.window");
  if (window !== "open" && window !== "notYet") return null;
  return (
    <span
      data-testid="check-in-window"
      data-window={window}
      className={cn(
        CHIP,
        window === "open"
          ? "border-transparent bg-brand-subtle text-brand-subtle-foreground"
          : "border-warn-border bg-warn-subtle text-warn-foreground",
      )}
    >
      {t(window, { time: formatTime(opensAt) })}
    </span>
  );
}

function TripHeader({
  tripId,
  manifest,
  window,
}: {
  tripId: string;
  manifest: Manifest;
  window: CheckInWindow;
}) {
  const t = useTranslations("trips.list.status");
  const locale = useLocale() as Locale;
  const { trip } = manifest;
  return (
    <header className="flex flex-col gap-1.5">
      <BackLink />
      <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
        <div className="flex flex-col gap-1">
          <h1 className="text-heading font-bold tabular-nums">
            {formatTime(trip.departureAt)} → {formatTime(trip.arrivalAt)}
          </h1>
          <p className="text-sm leading-snug text-ink-soft">
            {routeLabel(trip.origin, trip.destination, locale)}
          </p>
          <p className="text-caption text-muted">
            {trip.busPlate} · {formatTripDate(trip.departureAt, locale)}
          </p>
          <div className="mt-1 flex flex-wrap gap-2">
            <span
              data-testid="staff-trip-status"
              data-status={trip.status}
              className={cn(CHIP, STATUS_TONE[trip.status])}
            >
              {t(trip.status)}
            </span>
            <WindowChip window={window} opensAt={manifest.opensAt} />
          </div>
        </div>
        <StepControl tripId={tripId} manifest={manifest} />
      </div>
    </header>
  );
}

/** The reference box (C4 right column): opens the lookup dialog for a 6-character value. */
function LookupCard({
  tripId,
  viewerId,
  disabled,
  opensAt,
}: {
  tripId: string;
  viewerId: string;
  disabled: boolean;
  opensAt: string;
}) {
  const t = useTranslations("checkIn.lookup");
  const [value, setValue] = useState("");
  const [invalid, setInvalid] = useState(false);
  const [reference, setReference] = useState<string | null>(null);

  const submit = (e: SyntheticEvent) => {
    e.preventDefault();
    if (disabled) return;
    if (!isReference(value)) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    setReference(value.trim());
  };

  return (
    <section
      data-testid="lookup-card"
      className="flex flex-col gap-2 rounded-card border border-line bg-surface p-3.5"
    >
      <h2 className="hidden text-sm font-bold md:block">{t("cardTitle")}</h2>
      <form onSubmit={submit} className="flex items-start gap-2" noValidate>
        <div className="min-w-0 flex-1">
          <TextField
            id="lookup-reference"
            field="lookup-reference"
            label={<span className="sr-only">{t("title")}</span>}
            placeholder={t("placeholder")}
            autoComplete="off"
            autoCapitalize="characters"
            spellCheck={false}
            disabled={disabled}
            value={value}
            error={invalid ? t("hint") : undefined}
            onChange={(e) => {
              setValue(e.target.value);
              setInvalid(false);
            }}
          />
        </div>
        <Button
          type="submit"
          intent="outline"
          size="sm"
          data-testid="lookup-submit"
          disabled={disabled}
          className="mt-7"
        >
          {disabled ? t("opensAt", { time: formatTime(opensAt) }) : t("submit")}
        </Button>
      </form>
      {reference !== null ? (
        <LookupDialog
          key={reference}
          tripId={tripId}
          reference={reference}
          viewerId={viewerId}
          canCheckIn
          onClose={() => {
            setReference(null);
          }}
        />
      ) : null}
    </section>
  );
}

function HistoryPanel({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const t = useTranslations("checkIn");
  const query = useCheckInHistory(tripId);
  if (query.isPending) return <Skeleton />;
  if (!query.data) {
    return (
      <Alert tone="error">
        <div className="flex flex-wrap items-center gap-3">
          <span>{t("loadError")}</span>
          <Button
            intent="outline"
            size="sm"
            onClick={() => {
              void query.refetch();
            }}
          >
            {t("retry")}
          </Button>
        </div>
      </Alert>
    );
  }
  return <HistoryList items={query.data} viewerId={viewerId} />;
}

export interface StaffTripBodyProps {
  tripId: string;
  viewerId: string;
  manifest: Manifest;
  canManage: boolean;
  tab: Tab;
  onTab: (tab: Tab) => void;
  query: string;
  onQuery: (q: string) => void;
  /** A row check-in's non-success verdict (e.g. already_checked_in). */
  verdict: CheckInVerdict | null;
  onDismissVerdict: () => void;
  /** Translated error of the last failed row check-in. */
  errorText: string | null;
  busyTicketId: string | null;
  /** A row check-in is in flight: every row button waits, so no verdict is dropped. */
  checkInPending: boolean;
  onCheckIn: (row: ManifestRow) => void;
}

/** The loaded page: header, then the right column (summary, lookup) beside the tabbed list. */
export function StaffTripBody({
  tripId,
  viewerId,
  manifest,
  canManage,
  tab,
  onTab,
  query,
  onQuery,
  verdict,
  onDismissVerdict,
  errorText,
  busyTicketId,
  checkInPending,
  onCheckIn,
}: StaffTripBodyProps) {
  const t = useTranslations("checkIn");
  const window = checkInWindow(manifest);
  const controls = controlsFor(window, canManage);
  // C3 mobile says how many are left; C4 desktop says since when check-in is open.
  const note =
    window === "open" ? (
      <>
        <span className="md:hidden">{t("remaining", { count: remaining(manifest) })}</span>
        <span className="hidden md:inline">
          {t("window.openSince", { time: formatTime(manifest.opensAt) })}
        </span>
      </>
    ) : undefined;

  return (
    <div className="flex flex-1 flex-col gap-4" data-testid="staff-trip-page">
      <TripHeader tripId={tripId} manifest={manifest} window={window} />
      <div className="grid gap-4 md:grid-cols-[minmax(0,1fr)_20rem] md:items-start">
        <div className="flex flex-col gap-3 md:col-start-2 md:row-start-1">
          {window === "cancelled" ? (
            <Alert tone="error" data-testid="staff-trip-cancelled">
              {t("window.cancelledBody")}
            </Alert>
          ) : (
            <div className="rounded-card border border-line bg-surface p-3.5">
              <CheckInSummary checkedIn={manifest.checkedIn} total={manifest.total} note={note} />
            </div>
          )}
          {window === "closed" ? (
            <p data-testid="staff-trip-closed" className="text-sm text-muted">
              {t("window.closedNote")}
            </p>
          ) : null}
          {controls.show ? (
            <LookupCard
              tripId={tripId}
              viewerId={viewerId}
              disabled={controls.disabled}
              opensAt={manifest.opensAt}
            />
          ) : null}
        </div>
        <div className="flex min-w-0 flex-col gap-3 md:col-start-1 md:row-start-1">
          <div role="tablist" className="flex gap-1 border-b border-line">
            {(["manifest", "history"] as const).map((id) => (
              <button
                key={id}
                type="button"
                role="tab"
                id={`staff-trip-tab-${id}`}
                aria-selected={tab === id}
                aria-controls="staff-trip-panel"
                data-testid={`staff-trip-tab-${id}`}
                onClick={() => {
                  onTab(id);
                }}
                className={cn(
                  "-mb-px min-h-touch border-b-2 px-3.5 text-sm font-semibold md:min-h-0 md:py-2",
                  tab === id
                    ? "border-brand text-brand"
                    : "border-transparent text-muted hover:text-ink",
                )}
              >
                {t(`tabs.${id}`, {
                  count: id === "manifest" ? manifest.total : manifest.checkedIn,
                })}
              </button>
            ))}
          </div>
          <div
            role="tabpanel"
            id="staff-trip-panel"
            aria-labelledby={`staff-trip-tab-${tab}`}
            className="flex flex-col gap-3"
          >
            {verdict ? (
              <Alert
                tone={verdictTone(verdict.outcome) === "danger" ? "error" : "warn"}
                data-testid="row-verdict"
              >
                <div className="flex flex-col gap-2">
                  <VerdictCard verdict={verdict} viewerId={viewerId} />
                  <button
                    type="button"
                    onClick={onDismissVerdict}
                    className="self-start text-caption font-semibold underline"
                  >
                    {t("lookup.close")}
                  </button>
                </div>
              </Alert>
            ) : null}
            {errorText ? (
              <Alert tone="error" data-testid="row-error">
                {errorText}
              </Alert>
            ) : null}
            {tab === "manifest" ? (
              <ManifestList
                rows={manifest.rows}
                query={query}
                onQuery={onQuery}
                viewerId={viewerId}
                canCheckIn={controls.show}
                disabled={controls.disabled || checkInPending}
                busyTicketId={busyTicketId}
                onCheckIn={onCheckIn}
              />
            ) : (
              <HistoryPanel tripId={tripId} viewerId={viewerId} />
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

/** `/staff/trips/[tripId]`: the Staff check-in page (C3 mobile, C4 desktop, C9 closed states). */
export function StaffTripPage({ tripId, viewerId }: { tripId: string; viewerId: string }) {
  const t = useTranslations("checkIn");
  const tRoot = useTranslations();
  const ability = useAbility();
  const manifest = useManifest(tripId, { poll: true });
  const checkIn = useCheckIn(tripId);
  const [tab, setTab] = useState<Tab>("manifest");
  const [query, setQuery] = useState("");
  const [verdict, setVerdict] = useState<CheckInVerdict | null>(null);
  const [errorText, setErrorText] = useState<string | null>(null);

  if (manifest.isPending) return <Skeleton />;

  if (!manifest.data) {
    const notFound = parseApiError(manifest.error).status === 404;
    return (
      <div className="flex flex-1 flex-col gap-4" data-testid="staff-trip-page">
        <BackLink />
        {notFound ? (
          <div data-testid="staff-trip-not-found" className="flex flex-col items-start gap-3">
            <p className="text-muted">{t("page.notFound")}</p>
            <Link
              href="/staff"
              className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline"
            >
              {t("page.back")}
            </Link>
          </div>
        ) : (
          <Alert tone="error" data-testid="staff-trip-load-error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                onClick={() => {
                  void manifest.refetch();
                }}
              >
                {t("retry")}
              </Button>
            </div>
          </Alert>
        )}
      </div>
    );
  }

  const onCheckIn = (row: ManifestRow) => {
    setVerdict(null);
    setErrorText(null);
    checkIn.mutate(
      { ticketIds: [row.ticketId], method: "manual" },
      {
        onSuccess: (results) => {
          setVerdict(rowVerdict(results));
        },
        onError: (error) => {
          setErrorText(tRoot(errorMessageKey(parseApiError(error).code)));
        },
      },
    );
  };

  return (
    <StaffTripBody
      tripId={tripId}
      viewerId={viewerId}
      manifest={manifest.data}
      canManage={ability.can("manage", "CheckIn")}
      tab={tab}
      onTab={setTab}
      query={query}
      onQuery={setQuery}
      verdict={verdict}
      onDismissVerdict={() => {
        setVerdict(null);
      }}
      errorText={errorText}
      checkInPending={checkIn.isPending}
      busyTicketId={checkIn.isPending ? (checkIn.variables.ticketIds[0] ?? null) : null}
      onCheckIn={onCheckIn}
    />
  );
}
