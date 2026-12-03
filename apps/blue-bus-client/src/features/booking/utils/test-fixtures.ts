import type { Hold } from "@/types/hold";
import type { CheckoutValues } from "./passenger-schema";

export function holdFixture(tripId = "T1", seatNos = ["1A", "1B"]): Hold {
  return {
    id: "H1",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    total: "1300.00",
    legs: [
      {
        trip: {
          id: tripId,
          departureAt: "2026-12-03T01:00:00Z",
          arrivalAt: "2026-12-03T03:00:00Z",
          price: "650.00",
          busType: "standard",
          layout: "2-2",
          origin: { id: "S1", nameTh: "A", nameEn: null, province: "Chonburi" },
          destination: { id: "S2", nameTh: "B", nameEn: null, province: "Chonburi" },
          seatsLeft: 38,
          capacity: 40,
        },
        seatNos,
        price: "650.00",
        subtotal: "1300.00",
      },
    ],
  };
}

export function valuesFixture(): CheckoutValues {
  return {
    passengers: [
      { fullName: "Somchai Jaidee", idType: "national_id", idNumber: "1-1037-01234-52-1" },
      { fullName: "John  O'Neil", idType: "passport", idNumber: "aa 1234567" },
    ],
    contact: { phone: "081 234 5678", email: "Somchai@Example.com" },
  };
}
