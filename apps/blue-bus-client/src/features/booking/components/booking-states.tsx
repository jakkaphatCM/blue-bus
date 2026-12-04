"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";

export function BookingLoading() {
  const t = useTranslations("booking");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="booking-loading"
      className="flex flex-col gap-4"
    >
      <span className="sr-only">{t("loading")}</span>
      <div className="h-28 animate-pulse rounded-card border border-line bg-surface" />
      <div className="h-56 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function BookingNotFound() {
  const t = useTranslations("booking");
  return (
    <div
      data-testid="booking-not-found"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center lg:max-w-auth lg:self-center"
    >
      <p className="text-base font-semibold">{t("notFoundTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("notFoundHint")}</p>
      <Link href="/" className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}>
        {t("home")}
      </Link>
    </div>
  );
}

/** A failed booking load: not found (404/400, someone else's), or a retry. */
export function BookingLoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const t = useTranslations("booking");
  const { status, code } = parseApiError(error);
  if (code === "BOOKING_NOT_FOUND" || status === 404 || status === 400) {
    return <BookingNotFound />;
  }
  return (
    <Alert tone="error" data-testid="booking-error" className="items-center">
      <span className="flex flex-wrap items-center justify-between gap-3">
        <span>{t("loadError")}</span>
        <Button intent="outline" size="sm" onClick={onRetry}>
          {t("retry")}
        </Button>
      </span>
    </Alert>
  );
}
