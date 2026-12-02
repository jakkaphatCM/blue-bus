import { PageMain } from "@/components/page-main";
import { SearchForm } from "@/features/trips";

export function HomePage() {
  return (
    <>
      {/* Task 7: the resume-hold banner goes here (full width, under the header). */}
      <PageMain className="gap-3.5 pt-4 pb-8 lg:max-w-6xl lg:py-6">
        <SearchForm />
      </PageMain>
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
