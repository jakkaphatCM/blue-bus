export type SeatLeg = "outbound" | "return";

/**
 * A passenger's seats as shown at checkout: seat i is on leg i. With two legs
 * each seat names its leg ("ไป 10C", "กลับ 10C") so the same number on both
 * legs reads apart; one leg is the bare seat number.
 */
export function labelLegSeats(
  seatNos: string[],
  format: (leg: SeatLeg, seatNo: string) => string,
): string[] {
  if (seatNos.length < 2) return seatNos;
  return seatNos.map((seatNo, i) => format(i === 0 ? "outbound" : "return", seatNo));
}
