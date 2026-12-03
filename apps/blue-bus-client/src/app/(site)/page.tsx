import { PageMain } from "@/components/page-main";
import { HoldResumeBanner } from "@/features/seat-hold";
import { SearchForm } from "@/features/trips";

export function HomePage() {
  return (
    <>
      <HoldResumeBanner />
      <PageMain className="gap-3.5 px-4 pt-4 pb-8 lg:max-w-6xl lg:py-6">
        <SearchForm />
      </PageMain>
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
