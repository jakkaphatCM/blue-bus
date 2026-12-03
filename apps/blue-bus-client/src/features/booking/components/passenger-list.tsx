import { type ReactNode } from "react";
import { SeatChip } from "./seat-chip";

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
  return (
    <ul className="flex flex-col gap-2.5">
      {items.map((item) => (
        <li key={item.key} className="flex items-center gap-2.5 text-[0.9375rem]">
          {item.seatNos.map((n) => (
            <SeatChip key={n} seatNo={n} muted={muted} />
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
