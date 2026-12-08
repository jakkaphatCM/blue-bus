import { getTranslations } from "next-intl/server";
import { PageMain } from "@/components/page-main";
import { HoldResumeBanner } from "@/features/seat-hold";
import {
  parseSearchParams,
  SearchForm,
  SearchNavigationProvider,
  TripResults,
} from "@/features/trips";
import { bangkokDateKey } from "@/lib/bangkok-time";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface TripsPageProps {
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("trips");
  return { title: t("title") };
}

export async function TripsPage({ searchParams }: TripsPageProps) {
  const query = await searchParams;
  const params = new URLSearchParams();
  for (const key of ["from", "to", "date", "return", "out"]) {
    const value = firstParam(query[key]);
    if (value !== undefined) params.set(key, value);
  }
  const { criteria, complete, outId } = parseSearchParams(params, bangkokDateKey(new Date()));
  return (
    <>
      <HoldResumeBanner />
      <PageMain className="gap-3.5 px-4 pt-4 pb-8 lg:max-w-6xl lg:gap-5 lg:py-6">
        {/* One search transition for both: the results turn to a skeleton the
            moment a new search is submitted. */}
        <SearchNavigationProvider>
          {/* Keyed by the search so a new url resets the form to its criteria. */}
          <SearchForm key={params.toString()} initial={criteria} outId={outId} />
          {complete ? <TripResults criteria={complete} outId={outId} /> : null}
        </SearchNavigationProvider>
      </PageMain>
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default TripsPage;
