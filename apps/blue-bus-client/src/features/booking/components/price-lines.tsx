"use client";

import { useTranslations } from "next-intl";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";

export function money(amount: string): string {
  return formatCurrency(Number(amount));
}

export interface PriceLine {
  key: string;
  count: number;
  /** Per seat, decimal string. */
  price: string;
  subtotal: string;
}

export interface PriceLinesProps {
  lines: PriceLine[];
  total: string;
  totalLabel: string;
  /** A rule between the lines and the total (M2, D2, D3; not D1). */
  rule?: boolean;
  totalClassName?: string;
}

/**
 * "2 ที่ × ฿550.00 … ฿1,100.00" per leg, then the total. Amounts come from
 * the API. With two legs each line starts with its leg ("เที่ยวไป",
 * "เที่ยวกลับ"), in leg order; one leg reads as it always has.
 */
export function PriceLines({
  lines,
  total,
  totalLabel,
  rule = true,
  totalClassName,
}: PriceLinesProps) {
  const t = useTranslations("booking");
  return (
    <>
      {lines.map((line, i) => (
        <div
          key={line.key}
          data-testid="price-line"
          className="flex items-baseline justify-between gap-3 text-sm text-muted"
        >
          <span>
            {lines.length > 1
              ? t("legSeatsTimesPrice", {
                  leg: t(i === 0 ? "outbound" : "return"),
                  count: line.count,
                  price: money(line.price),
                })
              : t("seatsTimesPrice", { count: line.count, price: money(line.price) })}
          </span>
          <span className="tabular-nums">{money(line.subtotal)}</span>
        </div>
      ))}
      {rule ? <div className="h-px bg-line" /> : null}
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-lead font-semibold">{totalLabel}</span>
        <span className={cn("font-bold tabular-nums", totalClassName)}>{money(total)}</span>
      </div>
    </>
  );
}
