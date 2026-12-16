// Test data and the static-render wrapper shared by the bus page tests (no DOM in this app).
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import th from "../../../../messages/th.json";
import type { BusDetail, BusUpcomingTrip } from "../types";
import { seatLayout } from "../utils/seat-layout";

const moChit = {
  id: "s1",
  nameTh: "หมอชิต 2",
  nameEn: "Mo Chit 2",
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2",
};
const arcade = {
  id: "s2",
  nameTh: "อาเขต",
  nameEn: "Arcade",
  province: "เชียงใหม่",
  provinceEn: null,
  address: "ถนนมหิดล",
};

function trip(n: number, booked: number): BusUpcomingTrip {
  return {
    id: `t${String(n)}`,
    departureAt: `2026-12-${String(13 + n).padStart(2, "0")}T14:00:00Z`,
    origin: moChit,
    destination: arcade,
    booked,
    movable: booked === 0,
  };
}

/** A new bus: no slot, no trip; the layout may change and it may be deleted. */
export const unusedBus: BusDetail = {
  id: "b1",
  plate: "12-3456 เชียงใหม่",
  type: "vip",
  layout: "2-1",
  rowCount: 10,
  capacity: 30,
  status: "active",
  seats: seatLayout("2-1", 10),
  activeSchedules: [],
  upcomingTrips: [],
  layoutVerdict: { allowed: true, reason: null, tripCount: 0 },
  delete: { allowed: true, reason: null, tripCount: 0, scheduleCount: 0 },
  images: [],
  showImages: false,
};

/** In use: one active slot, 3 booked and 11 movable upcoming trips, 65 trips in all. */
export const busInUse: BusDetail = {
  ...unusedBus,
  id: "b2",
  plate: "11-1101 กรุงเทพมหานคร",
  rowCount: 8,
  capacity: 24,
  seats: seatLayout("2-1", 8),
  activeSchedules: [
    {
      id: "sc1",
      departureTime: "21:00",
      weekdays: [1, 2, 3, 4, 5, 6, 7],
      origin: moChit,
      destination: arcade,
    },
  ],
  upcomingTrips: [
    trip(1, 12),
    trip(2, 4),
    trip(3, 1),
    ...Array.from({ length: 11 }, (_, i) => trip(4 + i, 0)),
  ],
  layoutVerdict: { allowed: false, reason: "has_trips", tripCount: 65 },
  delete: { allowed: false, reason: "has_trips", tripCount: 65, scheduleCount: 1 },
};

/** `count` images at positions 1..count, each with its own URL. */
export function withImages(count: number, bus: BusDetail = unusedBus): BusDetail {
  return {
    ...bus,
    images: Array.from({ length: count }, (_, i) => ({
      id: `img${String(i + 1)}`,
      url: `https://cdn.example/bus-images/${bus.id}/u${String(i + 1)}.jpg`,
      position: i + 1,
    })),
  };
}

export function wrap(node: ReactNode): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        {node}
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

/** The text a reader gets: tags dropped. */
export function text(html: string): string {
  return html.replace(/<[^>]+>/g, "");
}

/** The opening tag of the button with this test id, or "". */
export function button(html: string, testId: string): string {
  return new RegExp(`<button[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";
}
