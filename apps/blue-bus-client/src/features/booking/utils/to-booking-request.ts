import type { IdDocType } from "@/types/booking";
import type { Hold } from "@/types/hold";
import {
  normalizeIdNumber,
  normalizeName,
  normalizePhone,
  type CheckoutValues,
} from "./passenger-schema";

export interface CreateBookingBody {
  holdId: string;
  contact: { phone: string; email: string };
  passengers: {
    fullName: string;
    idType: IdDocType;
    idNumber: string;
    seats: { tripId: string; seatNo: string }[];
  }[];
}

/** Passenger i takes seat i of each leg, in the hold's seat order. */
export function toBookingRequest(hold: Hold, values: CheckoutValues): CreateBookingBody {
  return {
    holdId: hold.id,
    contact: {
      phone: normalizePhone(values.contact.phone),
      email: values.contact.email.trim().toLowerCase(),
    },
    passengers: values.passengers.map((p, i) => ({
      fullName: normalizeName(p.fullName),
      idType: p.idType,
      idNumber: normalizeIdNumber(p.idType, p.idNumber),
      seats: hold.legs.flatMap((leg) => {
        const seatNo = leg.seatNos[i];
        return seatNo === undefined ? [] : [{ tripId: leg.trip.id, seatNo }];
      }),
    })),
  };
}
