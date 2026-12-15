export const BUS_IMAGE_TYPES = ["image/jpeg", "image/png", "image/webp"] as const;
export const BUS_IMAGE_MAX_BYTES = 5 * 1024 * 1024;
export const BUS_IMAGE_LIMIT = 3;

/** Client-side pre-check with the API's limits; the API still decides. */
export function checkImageFile(file: File): "UNSUPPORTED_TYPE" | "TOO_LARGE" | null {
  if (!(BUS_IMAGE_TYPES as readonly string[]).includes(file.type)) return "UNSUPPORTED_TYPE";
  if (file.size > BUS_IMAGE_MAX_BYTES) return "TOO_LARGE";
  return null;
}
