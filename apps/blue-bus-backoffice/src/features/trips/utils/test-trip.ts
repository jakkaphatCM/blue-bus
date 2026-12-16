import type { TripOpsView } from "../types";

const station = (province: string, nameTh: string) => ({
  id: nameTh,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});

/** The mockup's trip: 08:00 → 20:00 หมอชิต 2 → ภูเก็ต on จ. 7 ธ.ค. 2569, from a slot, 18/24 sold. */
export function tripView(over: Partial<TripOpsView> = {}): TripOpsView {
  return {
    id: "trip1",
    departureAt: "2026-12-07T01:00:00Z",
    arrivalAt: "2026-12-07T13:00:00Z",
    status: "scheduled",
    origin: station("กรุงเทพมหานคร", "หมอชิต 2"),
    destination: station("ภูเก็ต", "บขส. 2"),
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
    source: "schedule",
    seats: { sold: 18, pendingPayment: 2, held: 1, blocked: 0, free: 3, capacity: 24 },
    allowedSteps: [],
    locks: { route: true, bus: true, price: true, dateMove: true },
    cancellable: true,
    deleteBlock: "generated",
    coverage: [],
    unfinishedCancel: 0,
    ...over,
  };
}
