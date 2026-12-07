import type { ReactNode } from "react";

/**
 * "Origin → Destination" where each "province (station)" stays on one line, so a wrap can
 * only happen at the arrow.
 */
export function RouteText({ route }: { route: string }) {
  const parts = route.split(" → ");
  return parts.reduce<ReactNode[]>((out, part, i) => {
    if (i > 0) out.push(" → ");
    out.push(
      <span key={part + String(i)} className="whitespace-nowrap">
        {part}
      </span>,
    );
    return out;
  }, []);
}
