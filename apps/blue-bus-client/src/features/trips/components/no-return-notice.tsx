"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatTripDate } from "@/lib/bangkok-time";
import { RETURN_DATE_FIELD_ID } from "./date-field";

export interface NoReturnNoticeProps {
  returnDate: string;
  /** The outbound's one-way seat page. */
  oneWayHref: string;
}

/** RT-05: no return card can be chosen. */
export function NoReturnNotice({ returnDate, oneWayHref }: NoReturnNoticeProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  function changeReturnDate() {
    const field = document.getElementById(RETURN_DATE_FIELD_ID);
    if (!field) return;
    field.scrollIntoView({ block: "center" });
    field.click();
  }
  return (
    <div
      data-testid="no-return"
      className="flex flex-col gap-2 rounded-card border border-line bg-surface px-4 py-5 text-center"
    >
      <p className="text-base font-semibold">
        {t("noReturnTitle", { date: formatTripDate(returnDate, locale) })}
      </p>
      <p className="text-sm leading-relaxed text-muted">{t("noReturnHint")}</p>
      <div className="flex flex-col items-center gap-2 pt-1">
        <Button
          intent="outline"
          size="sm"
          data-testid="no-return-change-date"
          onClick={changeReturnDate}
        >
          {t("changeReturnDate")}
        </Button>
        <Link href={oneWayHref} data-testid="no-return-one-way" className="text-sm">
          {t("oneWayOnly")}
        </Link>
      </div>
    </div>
  );
}
