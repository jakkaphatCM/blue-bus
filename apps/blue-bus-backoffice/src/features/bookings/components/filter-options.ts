import { useTranslations } from "next-intl";
import type { DropdownOption } from "@/components/dropdown";
import { BOOKING_STATUSES, PAYMENT_STATUSES } from "../types";
import { BOOKING_STATUS_KEY, PAYMENT_STATUS_KEY } from "../utils/labels";

/** The status and payment selects of the bar (L1) and the sheet (LF); "" is "ทั้งหมด". */
export function useFilterOptions(): { status: DropdownOption[]; payment: DropdownOption[] } {
  const t = useTranslations("bookings");
  return {
    status: [
      { value: "", label: t("status.all") },
      ...BOOKING_STATUSES.map((s) => ({ value: s, label: t(BOOKING_STATUS_KEY[s]) })),
    ],
    payment: [
      { value: "", label: t("payment.all") },
      ...PAYMENT_STATUSES.map((s) => ({ value: s, label: t(PAYMENT_STATUS_KEY[s]) })),
    ],
  };
}
