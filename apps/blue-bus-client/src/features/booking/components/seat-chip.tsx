import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

/** A seat number chip; `muted` is the grey chip of a booking that expired (M4). */
export function SeatChip({
  seatNo,
  muted = false,
  className,
}: {
  seatNo: string;
  muted?: boolean;
  className?: string;
}) {
  const t = useTranslations("booking");
  return (
    <span
      className={cn(
        "rounded-lg px-2.5 py-1 text-sm font-semibold whitespace-nowrap",
        muted ? "bg-neutral-subtle text-muted" : "bg-brand-subtle text-brand-subtle-foreground",
        className,
      )}
    >
      <span className="sr-only">{t("seat")} </span>
      {seatNo}
    </span>
  );
}
