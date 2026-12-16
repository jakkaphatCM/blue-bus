import type { TripSummary } from "@/types/trip";
import type { Seat, SeatMap, SeatStatus } from "../types";

const TRIP: TripSummary = {
  id: "T1",
  departureAt: "2026-12-02T13:00:00Z",
  arrivalAt: "2026-12-02T23:00:00Z",
  price: "550.00",
  busType: "standard",
  layout: "2-2",
  origin: {
    id: "S1",
    nameTh: "หมอชิต 2",
    nameEn: null,
    province: "กรุงเทพมหานคร",
    provinceEn: null,
    address: "999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร",
  },
  destination: {
    id: "S2",
    nameTh: "อาเขต",
    nameEn: null,
    province: "เชียงใหม่",
    provinceEn: null,
    address: "ถนนมหิดล ตำบลช้างคลาน อำเภอเมืองเชียงใหม่",
  },
  seatsLeft: 4,
  capacity: 4,
};

export function seat(seatNo: string, status: SeatStatus = "available", version = 0): Seat {
  const row = Number.parseInt(seatNo, 10);
  const col = seatNo.charCodeAt(seatNo.length - 1) - "A".charCodeAt(0);
  return { seatNo, row, col, status, version };
}

/** A one-row 2-2 map (1A 1B | 1C 1D), all available at version 0 unless overridden. */
export function seatMap(seats: Seat[] = ["1A", "1B", "1C", "1D"].map((n) => seat(n))): SeatMap {
  return {
    trip: TRIP,
    bookable: true,
    layout: "2-2",
    rows: 1,
    aisleAfterCol: 1,
    seats,
    busImages: [],
    serverTime: "2026-12-02T10:00:00Z",
  };
}
