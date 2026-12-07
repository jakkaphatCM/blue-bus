import { parseApiError } from "@/lib/api-error";

// A 4xx will not change on a retry.
export const retryPolicy = (failures: number, error: unknown): boolean => {
  const { status } = parseApiError(error);
  return failures < 1 && (status === 0 || status >= 500);
};
