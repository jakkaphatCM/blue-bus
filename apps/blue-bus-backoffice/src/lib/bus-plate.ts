/**
 * "10-1003 กรุงเทพมหานคร" → number "10-1003", province "กรุงเทพมหานคร" (split at the
 * first space). Shared: the trip pages and the dashboard both draw the two parts apart.
 */
export function splitPlate(plate: string): { number: string; province: string } {
  const i = plate.indexOf(" ");
  return i === -1
    ? { number: plate, province: "" }
    : { number: plate.slice(0, i), province: plate.slice(i + 1).trim() };
}
