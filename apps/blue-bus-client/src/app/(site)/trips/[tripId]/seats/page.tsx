import { getTranslations } from "next-intl/server";
import { parseSeatList, SeatPage } from "@/features/seat-hold";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface SeatsPageProps {
  params: Promise<{ tripId: string }>;
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("seats");
  return { title: t("title") };
}

export async function SeatsPage({ params, searchParams }: SeatsPageProps) {
  const [{ tripId }, query] = await Promise.all([params, searchParams]);
  return (
    // Keyed by trip so another trip starts with a fresh selection and stream.
    // A legacy `?pax=` is ignored: the passenger count is the seats picked.
    <SeatPage key={tripId} tripId={tripId} initialSeats={parseSeatList(firstParam(query.seats))} />
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default SeatsPage;
