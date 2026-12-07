"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { CSSProperties, RefObject } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { errorMessageKey } from "@/features/auth";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { Manifest } from "../types";
import type { ScanState, ScannerMode } from "../utils/scanner-state";
import { VerdictCard } from "./verdict-card";

export interface ScannerViewProps {
  mode: ScannerMode;
  manifest: Manifest | null;
  state: ScanState;
  viewerId: string;
  videoRef: RefObject<HTMLVideoElement | null>;
  /** The QR detector is still loading, so nothing can be read yet. */
  preparing?: boolean;
  tripId: string;
  onCheckIn: () => void;
  onResume: () => void;
  onRetry: () => void;
}

/** The mockup's viewfinder corner marks (`.win::before`): a frame clipped down to its corners. */
const CORNERS: CSSProperties = {
  clipPath:
    "polygon(0 0,30% 0,30% 4%,4% 4%,4% 30%,0 30%,0 70%,4% 70%,4% 96%,30% 96%,30% 100%,70% 100%,70% 96%,96% 96%,96% 70%,100% 70%,100% 30%,96% 30%,96% 4%,70% 4%,70% 0,100% 0,100% 100%,0 100%)",
};

const PILL =
  "inline-flex min-h-touch items-center rounded-full bg-white/15 px-3.5 py-2 text-caption font-semibold text-white no-underline hover:bg-white/25 hover:text-white hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white";

const SHEET_BUTTON = "rounded-xl font-bold";

type SheetProps = Pick<ScannerViewProps, "state" | "viewerId" | "onCheckIn" | "onResume">;

function Sheet({ state, viewerId, onCheckIn, onResume }: SheetProps) {
  const t = useTranslations("checkIn");
  const tRoot = useTranslations();

  const resume = (
    <Button
      block
      data-testid="scanner-resume"
      className={cn(SHEET_BUTTON, "mt-2.5")}
      onClick={onResume}
    >
      {t("scanner.scanNext")}
    </Button>
  );

  switch (state.step) {
    case "scanning":
      return null;
    case "verifying":
      return (
        <p data-testid="scanner-verifying" className="py-2 text-center text-sm text-muted">
          {t("scanner.verifying")}
        </p>
      );
    case "verdict":
    case "checking": {
      const checking = state.step === "checking";
      return (
        <>
          <VerdictCard verdict={state.verdict} viewerId={viewerId} />
          {state.verdict.outcome === "valid" ? (
            <div className="mt-2.5 flex gap-2">
              <Button
                intent="outline"
                data-testid="scanner-cancel"
                className={cn(SHEET_BUTTON, "flex-1")}
                disabled={checking}
                aria-busy={checking}
                onClick={onResume}
              >
                {t("scanner.cancel")}
              </Button>
              <Button
                data-testid="scanner-check-in"
                className={cn(SHEET_BUTTON, "flex-[2]")}
                disabled={checking}
                aria-busy={checking}
                onClick={onCheckIn}
              >
                {t("scanner.checkIn")}
              </Button>
            </div>
          ) : (
            resume
          )}
        </>
      );
    }
    case "done":
      return (
        <>
          <VerdictCard verdict={state.verdict} viewerId={viewerId} compact />
          {resume}
        </>
      );
    case "error":
      return (
        <>
          <Alert tone="error" data-testid="scanner-error">
            {state.code !== null
              ? tRoot(errorMessageKey(state.code))
              : state.during === "checkIn"
                ? t("scanner.checkInError")
                : t("scanner.verifyError")}
          </Alert>
          {resume}
        </>
      );
  }
}

function CameraScreen(props: ScannerViewProps & { manifest: Manifest }) {
  const t = useTranslations("checkIn");
  const locale = useLocale() as Locale;
  const { manifest, state, tripId, videoRef } = props;
  const { trip } = manifest;
  const sheetOpen = state.step !== "scanning";
  const tripHref = `/staff/trips/${tripId}`;

  return (
    <div
      data-testid="scanner-camera"
      className="fixed inset-0 z-50 h-dvh overflow-hidden bg-[linear-gradient(160deg,#1e293b,#0f172a_60%,#334155)] text-white"
    >
      <video
        ref={videoRef}
        muted
        playsInline
        aria-hidden="true"
        className="absolute inset-0 size-full object-cover"
      />
      <div className="absolute inset-x-0 top-0 bg-linear-to-b from-black/60 to-transparent px-4 py-3.5 text-caption leading-normal">
        <b className="block text-lead tabular-nums">
          {formatTime(trip.departureAt)} → {formatTime(trip.arrivalAt)}
        </b>
        {routeLabel(trip.origin, trip.destination, locale)}
        <br />
        <span data-testid="scanner-count">
          {t("scanner.count", { done: manifest.checkedIn, total: manifest.total })}
        </span>
      </div>
      <div
        aria-hidden="true"
        className="absolute top-[42%] left-1/2 size-[230px] -translate-x-1/2 -translate-y-1/2 rounded-[18px] shadow-[0_0_0_999px_rgba(0,0,0,0.53)]"
      >
        <span
          className="absolute -inset-[3px] rounded-[20px] border-4 border-white"
          style={CORNERS}
        />
      </div>
      {state.step === "scanning" ? (
        <p className="absolute inset-x-0 top-[calc(42%+140px)] text-center text-lead">
          {props.preparing ? t("scanner.preparing") : t("scanner.hint")}
        </p>
      ) : null}
      {sheetOpen ? null : (
        <div className="absolute inset-x-0 bottom-0 flex justify-between gap-2 bg-linear-to-b from-transparent to-black/65 px-4 pt-3.5 pb-[max(0.875rem,env(safe-area-inset-bottom))]">
          <Link href={tripHref} data-testid="scanner-close" className={PILL}>
            ✕ {t("scanner.close")}
          </Link>
          <Link href={`${tripHref}?lookup=1`} data-testid="scanner-type-reference" className={PILL}>
            ⌨ {t("scanner.typeReference")}
          </Link>
        </div>
      )}
      <div
        role="status"
        aria-live="polite"
        data-testid="scanner-sheet"
        className="absolute inset-x-0 bottom-0"
      >
        {sheetOpen ? (
          <div className="rounded-t-[18px] bg-page p-3.5 pb-[max(0.875rem,env(safe-area-inset-bottom))] text-ink">
            <Sheet
              state={state}
              viewerId={props.viewerId}
              onCheckIn={props.onCheckIn}
              onResume={props.onResume}
            />
          </div>
        ) : null}
      </div>
    </div>
  );
}

function Crumb({ tripId, manifest }: { tripId: string; manifest: Manifest | null }) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  const href = manifest ? `/staff/trips/${tripId}` : "/staff";
  return (
    <Link
      href={href}
      data-testid="scanner-back"
      className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline md:min-h-0"
    >
      ‹{" "}
      {manifest
        ? `${formatTime(manifest.trip.departureAt)} ${routeLabel(manifest.trip.origin, manifest.trip.destination, locale)}`
        : t("title")}
    </Link>
  );
}

function ShellCard({
  mode,
  manifest,
  tripId,
  onRetry,
}: Pick<ScannerViewProps, "mode" | "manifest" | "tripId" | "onRetry">) {
  const t = useTranslations("checkIn");
  const tripHref = `/staff/trips/${tripId}`;

  if (mode === "denied" || mode === "unavailable") {
    return (
      <div
        data-testid={`scanner-${mode}`}
        className="mt-2.5 flex flex-col items-center gap-2 rounded-card border border-line bg-surface p-4 text-center"
      >
        <span aria-hidden="true" className="text-[34px] leading-none">
          📷
        </span>
        <p className="font-bold">{t(`scanner.${mode}.title`)}</p>
        <p className="text-caption text-muted">{t(`scanner.${mode}.body`)}</p>
        <Button intent="outline" data-testid="scanner-retry" onClick={onRetry}>
          {t("scanner.retry")}
        </Button>
        <Link
          href={`${tripHref}?lookup=1`}
          data-testid="scanner-use-reference"
          className={cn(buttonVariants(), "mt-1.5")}
        >
          {t("scanner.useReference")}
        </Link>
      </div>
    );
  }

  if (mode === "notYet" && manifest) {
    return (
      <Alert tone="warn" data-testid="scanner-not-open">
        {t("window.notYet", { time: formatTime(manifest.opensAt) })}
      </Alert>
    );
  }
  if (mode === "closed") {
    return (
      <p data-testid="scanner-not-open" className="text-sm text-muted">
        {t("window.closedNote")}
      </p>
    );
  }
  if (mode === "cancelled") {
    return (
      <Alert tone="error" data-testid="scanner-not-open">
        {t("window.cancelledBody")}
      </Alert>
    );
  }
  if (mode === "notFound") {
    return (
      <div data-testid="scanner-not-found" className="flex flex-col items-start gap-3">
        <p className="text-muted">{t("page.notFound")}</p>
        <Link
          href="/staff"
          className="inline-flex min-h-touch items-center text-sm font-semibold text-brand hover:underline"
        >
          {t("page.back")}
        </Link>
      </div>
    );
  }
  if (mode === "loadError") {
    return (
      <Alert tone="error" data-testid="scanner-load-error">
        <div className="flex flex-wrap items-center gap-3">
          <span>{t("loadError")}</span>
          <Button intent="outline" size="sm" onClick={onRetry}>
            {t("retry")}
          </Button>
        </div>
      </Alert>
    );
  }
  return (
    <div
      aria-hidden="true"
      data-testid="scanner-loading"
      className="h-40 animate-pulse rounded-card border border-line bg-surface"
    />
  );
}

/** The scanner: full-screen camera with a result sheet (C7), or a normal page card (C8 and the closed states). */
export function ScannerView(props: ScannerViewProps) {
  const t = useTranslations("checkIn");
  if (props.mode === "camera" && props.manifest) {
    return <CameraScreen {...props} manifest={props.manifest} />;
  }
  return (
    <div className="flex flex-1 flex-col gap-2" data-testid="scanner-page">
      <Crumb tripId={props.tripId} manifest={props.manifest} />
      <h1 className="text-heading font-bold">{t("scanner.pageTitle")}</h1>
      <ShellCard
        mode={props.mode}
        manifest={props.manifest}
        tripId={props.tripId}
        onRetry={props.onRetry}
      />
    </div>
  );
}
