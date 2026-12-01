import { useTranslations } from "next-intl";

export function HomePage() {
  const t = useTranslations();
  return (
    <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col justify-center gap-2 p-6">
      <h1 className="text-title font-bold">{t("common.appName")}</h1>
      <p className="text-muted">{t("home.tagline")}</p>
    </main>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
