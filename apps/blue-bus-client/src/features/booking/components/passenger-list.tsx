import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { labelLegSeats } from "../utils/leg-seats";
import { SeatChip } from "./seat-chip";

/** A passenger's seats, each naming its leg on a round trip ("ไป 10C", "กลับ 10C"). */
export function useLegSeatTexts(): (seatNos: string[]) => string[] {
  const t = useTranslations("booking");
  return (seatNos) =>
    labelLegSeats(seatNos, (leg, seatNo) =>
      t(leg === "outbound" ? "seatOutbound" : "seatReturn", { seatNo }),
    );
}

export interface PassengerListItem {
  key: string;
  seatNos: string[];
  name: ReactNode;
  /** The masked document line ("บัตรประชาชน •••• 4521"); left out on M4. */
  detail?: ReactNode;
}

/** Seat chips and the passenger's name, one row per passenger (M2, M3, D1c). */
export function PassengerList({
  items,
  muted = false,
}: {
  items: PassengerListItem[];
  muted?: boolean;
}) {
  const seatTexts = useLegSeatTexts();
  return (
    <ul className="flex flex-col gap-2.5">
      {items.map((item) => (
        <li key={item.key} className="flex items-center gap-2.5 text-lead">
          {seatTexts(item.seatNos).map((text, i) => (
            // By leg: both legs can have the same seat number.
            <SeatChip key={i} seatNo={text} muted={muted} />
          ))}
          {item.detail ? (
            <span className="flex min-w-0 flex-col">
              <span>{item.name}</span>
              <span className="text-caption text-muted">{item.detail}</span>
            </span>
          ) : (
            <span>{item.name}</span>
          )}
        </li>
      ))}
    </ul>
  );
}
