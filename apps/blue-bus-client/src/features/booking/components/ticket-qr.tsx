"use client";

import { useMemo } from "react";
import { cn } from "@/lib/utils";
import { qrModules, qrPathData } from "../utils/ticket-qr";

/** The quiet zone a scanner needs around the code, in modules. */
const QUIET = 4;

// Literal colours on purpose: a QR must stay dark-on-white whatever the
// theme does to the ink and surface tokens.
const LIGHT = "#ffffff";
const DARK = "#0f172a";

/** The ticket's signed token as an SVG QR code (error correction M). */
export function TicketQr({
  token,
  label,
  className,
}: {
  token: string;
  label: string;
  className?: string;
}) {
  const { size, d } = useMemo(() => {
    const modules = qrModules(token);
    return { size: modules.length + QUIET * 2, d: qrPathData(modules, QUIET) };
  }, [token]);
  return (
    <svg
      role="img"
      aria-label={label}
      viewBox={`0 0 ${String(size)} ${String(size)}`}
      shapeRendering="crispEdges"
      data-testid="ticket-qr"
      className={cn("block", className)}
    >
      <rect width={size} height={size} fill={LIGHT} />
      <path d={d} fill={DARK} />
    </svg>
  );
}
