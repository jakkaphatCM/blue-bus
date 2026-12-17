import type { CheckInTrip, CheckInVerdict, Manifest, ManifestLayout, ManifestRow } from "../types";

export const trip: CheckInTrip = {
  id: "01TRIP0000000000000000000A",
  departureAt: "2026-12-07T01:00:00Z",
  arrivalAt: "2026-12-07T13:00:00Z",
  status: "scheduled",
  origin: {
    id: "o",
    nameTh: "หมอชิต 2",
    nameEn: "Mo Chit 2",
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "ถนนทดสอบ",
  },
  destination: {
    id: "d",
    nameTh: "บขส. 2",
    nameEn: null,
    province: "ภูเก็ต",
    provinceEn: null,
    address: "ถนนทดสอบ",
  },
  busPlate: "11-1113 กรุงเทพมหานคร",
};

const checkedIn = {
  at: "2026-12-06T23:42:00Z",
  staffId: "01STAFF",
  staffName: "สมพร",
  method: "qr" as const,
};

export function manifestRow(over: Partial<ManifestRow> = {}): ManifestRow {
  return {
    ticketId: "01TICKET1A",
    passengerName: "สมชาย ใจดี",
    seatNo: "1A",
    bookingReference: "K7M2QX",
    checkIn: checkedIn,
    bookingCancelled: false,
    ...over,
  };
}

/** The mockup's C3 list: 1A/1B checked in, 1C not, 2A in, 2B not, 10A cancelled later. */
export function manifestRows(): ManifestRow[] {
  return [
    manifestRow(),
    manifestRow({ ticketId: "01TICKET1B", passengerName: "สมหญิง ใจดี", seatNo: "1B" }),
    manifestRow({
      ticketId: "01TICKET1C",
      passengerName: "John Carter",
      seatNo: "1C",
      bookingReference: "P4D9TA",
      checkIn: null,
    }),
    manifestRow({
      ticketId: "01TICKET2A",
      passengerName: "วรรณา ศรีสุข",
      seatNo: "2A",
      bookingReference: "R2XH8M",
    }),
    manifestRow({
      ticketId: "01TICKET2B",
      passengerName: "ธนา พงษ์ไทย",
      seatNo: "2B",
      bookingReference: "R2XH8M",
      checkIn: null,
    }),
    manifestRow({
      ticketId: "01TICKET10A",
      passengerName: "อรุณี แก้วมณี",
      seatNo: "10A",
      bookingReference: "W8N3KD",
      bookingCancelled: true,
    }),
  ];
}

/** A 2-2 bus of `rows` rows: seats 1A..{rows}D, aisle after column B. */
export function layout22(rows = 10): ManifestLayout {
  const seats = [];
  for (let row = 1; row <= rows; row++) {
    for (const [col, letter] of ["A", "B", "C", "D"].entries()) {
      seats.push({ seatNo: `${String(row)}${letter}`, row, col });
    }
  }
  return { rows, aisleAfterCol: 1, seats };
}

export function manifest(over: Partial<Manifest> = {}): Manifest {
  return {
    trip,
    opensAt: "2026-12-06T23:00:00Z",
    checkedIn: 4,
    total: 6,
    serverTime: "2026-12-07T00:30:00Z",
    rows: manifestRows(),
    allowedSteps: [],
    overdue: false,
    layout: layout22(),
    ...over,
  };
}

export function verdict(over: Partial<CheckInVerdict> = {}): CheckInVerdict {
  return {
    outcome: "valid",
    ticketId: "01TICKET1C",
    passengerName: "John Carter",
    seatNo: "1C",
    bookingReference: "P4D9TA",
    bookingStatus: "confirmed",
    paymentStatus: "paid",
    checkIn: null,
    realTrip: null,
    opensAt: null,
    ...over,
  };
}
