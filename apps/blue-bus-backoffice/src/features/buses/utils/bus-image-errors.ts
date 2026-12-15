import { errorMessageKey, fieldErrorMessageKey } from "@/features/auth";
import type { ApiError } from "@/lib/api-error";

/** The reason after "อัปโหลดไม่สำเร็จ": a field's code for a refused request, else the error's. */
export function uploadFailureKey(error: ApiError): string {
  const [field] = error.fields;
  if (error.code === "VALIDATION_FAILED" && field) return fieldErrorMessageKey(field.code);
  return errorMessageKey(error.code);
}
