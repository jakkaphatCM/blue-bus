import type { StaffTripView } from "../types";

/** The mockup's P7 trip: 08:00 → 20:00 หมอชิต 2 → ภูเก็ต on จ. 7 ธ.ค. 2569, 18/24 sold. */
export function staffTrip(over: Partial<StaffTripView> = {}): StaffTripView {
  return {
    id: "trip1",
    departureAt: "2026-12-07T01:00:00Z",
    arrivalAt: "2026-12-07T13:00:00Z",
    status: "scheduled",
    origin: {
      id: "o",
      nameTh: "หมอชิต 2",
      nameEn: null,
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
    assignable: true,
    notAssignableReason: null,
    assigned: false,
    coveredByHomeStation: true,
    routeId: "r1",
    price: "1000.00",
    bookingOpen: true,
    seatsSold: 18,
    capacity: 24,
    scheduleId: "s1",
    scheduleOverride: false,
    overdue: false,
    allowedSteps: [],
    carriedOver: false,
    checkedIn: 12,
    passengers: 18,
    checkInOpensAt: "2026-12-06T23:00:00Z",
    ...over,
  };
}
