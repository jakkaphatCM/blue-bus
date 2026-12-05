"use client";

import { useTranslations } from "next-intl";
import { useId } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import type { ApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { useDownloadTickets, type TicketsDownloadState } from "../hooks/use-download-tickets";
import { downloadErrorCode } from "../utils/tickets-download";

function DownloadIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4.5 flex-none"
    >
      <path d="M12 4v11m0 0-4.5-4.5M12 15l4.5-4.5M5 19h14" />
    </svg>
  );
}

/** M5: why the download failed; the API's own message when it has one (Review Focus 2). */
function DownloadFailed({ error }: { error: ApiError }) {
  const t = useTranslations("ticket");
  const { formError } = useErrorText();
  const code = downloadErrorCode(error);
  return (
    <Alert tone="error" data-testid="tickets-download-error">
      <b className="font-bold">{t("failed")}</b> {code ? formError(code) : t("failedHint")}
    </Alert>
  );
}

/**
 * The PDF of every ticket. `inline` (M1, M5): an outline button under the
 * pager with the travel hint. `card` (D1, and the booking page's tickets card):
 * a titled card. Busy: disabled with a spinner (D1); failed: an alert and
 * "try again" (M5).
 */
export function TicketsDownload({
  booking,
  variant = "inline",
  state,
  hint = true,
  testId = "tickets-download",
}: {
  booking: Booking;
  variant?: "inline" | "card";
  /** Show the travel hint; the booking page's tickets card (M6) leaves it out. */
  hint?: boolean;
  testId?: string;
  /**
   * A `useDownloadTickets` result to share. A page that shows two variants
   * (the ticket page: inline below lg, card from lg) passes one, so the whole
   * page has one in-flight guard; without it the component owns its own.
   */
  state?: TicketsDownloadState;
}) {
  return state ? (
    <DownloadPanel variant={variant} state={state} hint={hint} testId={testId} />
  ) : (
    <OwnDownload booking={booking} variant={variant} hint={hint} testId={testId} />
  );
}

function OwnDownload({
  booking,
  ...rest
}: {
  booking: Booking;
  variant: "inline" | "card";
  hint: boolean;
  testId: string;
}) {
  return <DownloadPanel {...rest} state={useDownloadTickets(booking)} />;
}

function DownloadPanel({
  variant,
  hint: withHint,
  testId,
  state: { download, busy, error },
}: {
  variant: "inline" | "card";
  hint: boolean;
  testId: string;
  state: TicketsDownloadState;
}) {
  const t = useTranslations("ticket");
  const hintId = useId();
  const showHint = withHint && (variant === "card" || error === null);

  let label;
  if (busy) {
    label = (
      <>
        <span
          aria-hidden="true"
          className="size-4.5 flex-none animate-spin rounded-full border-3 border-line border-t-brand motion-reduce:animate-none"
        />
        {t("busy")}
      </>
    );
  } else if (error) {
    label = t("retry");
  } else {
    label = (
      <>
        <DownloadIcon />
        {t("download")}
      </>
    );
  }

  const button = (
    <Button
      intent="outline"
      size="lg"
      block
      disabled={busy}
      aria-busy={busy}
      aria-describedby={showHint ? hintId : undefined}
      data-testid={testId}
      onClick={download}
      className={cn(
        "font-semibold",
        busy && "disabled:border-divider disabled:text-muted disabled:opacity-100",
      )}
    >
      {label}
    </Button>
  );
  const hintText = (
    <span
      id={hintId}
      className={cn("text-caption text-muted", variant === "inline" && "text-center")}
    >
      {t("offlineHint")}
    </span>
  );

  if (variant === "card") {
    return (
      <section className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5">
        <h2 className="text-base font-semibold">{t("pdfCard.title")}</h2>
        <span className="-mt-1.5 text-sm text-muted">{t("pdfCard.subtitle")}</span>
        {error ? <DownloadFailed error={error} /> : null}
        {button}
        {hintText}
      </section>
    );
  }
  return (
    <div className={cn("flex flex-col", error ? "gap-3.5" : "gap-2")}>
      {error ? <DownloadFailed error={error} /> : null}
      {button}
      {showHint ? hintText : null}
    </div>
  );
}
