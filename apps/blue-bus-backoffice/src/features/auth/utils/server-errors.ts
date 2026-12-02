import type { FieldValues, Path, UseFormSetError } from "react-hook-form";
import type { ApiError } from "@/lib/api-error";

/**
 * Puts the API's field errors on the matching form fields (message = field
 * code). Returns false when the error has a field the form does not show, so
 * the caller falls back to the top-level message.
 */
export function applyFieldErrors<T extends FieldValues>(
  error: ApiError,
  formFields: readonly Path<T>[],
  setError: UseFormSetError<T>,
): boolean {
  if (error.fields.length === 0) return false;
  let allShown = true;
  for (const { field, code } of error.fields) {
    const target = formFields.find((name) => name === field);
    if (target) setError(target, { type: "server", message: code });
    else allShown = false;
  }
  return allShown;
}
