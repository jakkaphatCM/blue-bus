/** Next.js page `searchParams` value. */
export type SearchParamValue = string | string[] | undefined;

/** The first value of a query parameter (`?a=1&a=2` → "1"). */
export function firstParam(value: SearchParamValue): string | undefined {
  return Array.isArray(value) ? value[0] : value;
}
