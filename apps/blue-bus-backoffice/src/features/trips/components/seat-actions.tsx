import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { sortSeatNos } from "../utils/seat-select";
import { Spinner } from "./spinner";

export type SeatWrite = "block" | "unblock";

export interface SeatActionsProps {
  /** Selected free seats, in seat order. */
  block: string[];
  /** Selected blocked seats, in seat order. */
  unblock: string[];
  /** The write in flight, if any: every button waits for it. */
  busy: SeatWrite | null;
  onWrite: (write: SeatWrite, seatNos: string[]) => void;
  onClear: () => void;
}

/**
 * What to do with the selection: a side card from md (S1), a bar fixed to the
 * bottom of the screen below md that shows only while seats are selected (S2).
 */
export function SeatActions({ block, unblock, busy, onWrite, onClear }: SeatActionsProps) {
  const t = useTranslations("trips.seatsPage.selection");
  const seats = sortSeatNos([...block, ...unblock]).join(", ");
  const count = block.length + unblock.length;
  const write = (kind: SeatWrite, seatNos: string[], label: string) =>
    seatNos.length > 0 ? (
      <Button
        size="sm"
        data-testid={`seats-${kind}`}
        disabled={busy !== null}
        aria-busy={busy === kind}
        onClick={() => {
          onWrite(kind, seatNos);
        }}
      >
        {busy === kind ? <Spinner /> : null}
        {label}
      </Button>
    ) : null;

  return (
    <section
      aria-label={t("title")}
      data-testid="seat-actions"
      className={cn(
        "flex flex-col gap-2 border-line bg-surface",
        "md:rounded-card md:border md:px-4 md:py-3.5",
        "max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:z-20 max-md:flex-row max-md:flex-wrap max-md:items-center max-md:justify-between max-md:border-t max-md:px-4 max-md:pt-2.5 max-md:pb-[max(0.625rem,env(safe-area-inset-bottom))] max-md:shadow-lg",
        count === 0 && "max-md:hidden",
      )}
    >
      <h2 className="text-lead font-semibold max-md:hidden">{t("title")}</h2>
      {count > 0 ? (
        <>
          <p data-testid="seats-selected" className="min-w-0 max-md:text-caption max-md:text-muted">
            <span className="md:hidden">{t("list", { seats })}</span>
            <b className="font-bold tabular-nums max-md:hidden">{seats}</b>
          </p>
          <p className="text-xs text-faint max-md:hidden">
            {block.length > 0 ? t("hintBlock") : t("hintUnblock")}
          </p>
          <div className="flex flex-wrap items-center gap-2 md:mt-1">
            {write("block", block, t("block", { count: block.length }))}
            {write("unblock", unblock, t("unblock", { count: unblock.length }))}
            <Button
              intent="outline"
              size="sm"
              data-testid="seats-clear"
              disabled={busy !== null}
              onClick={onClear}
            >
              {t("clear")}
            </Button>
          </div>
        </>
      ) : (
        <p className="text-sm text-faint">{t("none")}</p>
      )}
    </section>
  );
}
