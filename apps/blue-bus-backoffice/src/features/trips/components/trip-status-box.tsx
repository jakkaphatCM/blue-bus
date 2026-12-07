"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { errorMessageKey } from "@/features/auth";
import type { TripOpsView, TripStep } from "../types";
import { departAvailableAt, primaryStep, undoStep } from "../utils/trip-ops";
import { Spinner } from "./spinner";
import { BoxLabel, PageBox, StatusChip } from "./trip-parts";

/**
 * P1–P3 status box: the bare status, the one next step ("ออกแล้ว" / "ถึงแล้ว")
 * and a one-step undo link. Before the depart window "ออกแล้ว" is disabled and
 * says when it opens. The server's `allowedSteps` decides; a refused step
 * shows its message and the page refetches.
 */
export function TripStatusBox({
  trip,
  busy,
  errorCode,
  onStep,
}: {
  trip: Pick<TripOpsView, "status" | "allowedSteps" | "departureAt">;
  busy: boolean;
  /** Code of the last failed step, if any. */
  errorCode: string | null;
  onStep: (to: TripStep) => void;
}) {
  const t = useTranslations("trips.page.status");
  const tRoot = useTranslations();
  const next = primaryStep(trip);
  const undo = undoStep(trip);
  // A scheduled trip outside the depart window still shows the step, disabled.
  const waiting = next === null && trip.status === "scheduled";
  const step = next ?? (waiting ? "departed" : null);
  return (
    <PageBox testId="trip-status-box">
      <BoxLabel>{t("label")}</BoxLabel>
      <div className="mt-1 mb-2.5">
        <StatusChip chip={trip.status} />
      </div>
      {step === "departed" || step === "completed" ? (
        <Button
          size="sm"
          data-testid="trip-step"
          disabled={waiting || busy}
          aria-busy={busy}
          className="max-md:w-full"
          onClick={() => {
            onStep(step);
          }}
        >
          {busy ? <Spinner /> : null}
          {t(`step.${step}`)}
        </Button>
      ) : null}
      {waiting ? (
        <p className="mt-1.5 text-caption text-faint">
          {t("availableAt", { time: departAvailableAt(trip) })}
        </p>
      ) : null}
      {undo === "scheduled" || undo === "departed" ? (
        <button
          type="button"
          data-testid="trip-undo"
          disabled={busy}
          onClick={() => {
            onStep(undo);
          }}
          className="mt-2 inline-flex min-h-touch items-center gap-1 self-start text-caption font-semibold text-brand hover:underline disabled:opacity-60 md:min-h-0"
        >
          <span aria-hidden="true">↶</span>
          {t(`undo.${undo}`)}
        </button>
      ) : null}
      {errorCode ? (
        <Alert tone="error" className="mt-2.5" data-testid="trip-step-error">
          {tRoot(errorMessageKey(errorCode))}
        </Alert>
      ) : null}
    </PageBox>
  );
}
