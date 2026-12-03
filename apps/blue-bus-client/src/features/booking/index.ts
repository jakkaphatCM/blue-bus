export { CheckoutPage } from "./components/checkout-page";
export { BookingPage } from "./components/booking-page";
export { createBooking, fetchBooking } from "./api/bookings-api";
export { useBooking, useCreateBooking } from "./api/use-bookings";
export {
  checkoutSchema,
  normalizeIdNumber,
  normalizeName,
  normalizePhone,
  validThaiNationalId,
  type CheckoutParsed,
  type CheckoutValues,
} from "./utils/passenger-schema";
export {
  clearDraft,
  fitDraftToSeats,
  loadDraft,
  reholdVariables,
  saveDraft,
  type CheckoutDraft,
  type LoadDraftOptions,
} from "./utils/draft-storage";
export { toBookingRequest, type CreateBookingBody } from "./utils/to-booking-request";
