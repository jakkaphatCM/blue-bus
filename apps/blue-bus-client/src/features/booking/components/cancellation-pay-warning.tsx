"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";

/** C11: warns before payment that the booking cannot be cancelled once paid. */
export function CancellationPayWarning() {
  const t = useTranslations("cancellation");
  return (
    <Alert tone="warn" data-testid="cancellation-pay-warning">
      <b className="font-semibold">{t("payWarning.title")}</b> {t("payWarning.body")}
    </Alert>
  );
}
