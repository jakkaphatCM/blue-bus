import { useTranslations } from "next-intl";

export function HomePage() {
  const t = useTranslations();
  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-2 p-6">
      <h1 className="text-2xl font-semibold">{t("common.appName")}</h1>
      <p>{t("home.tagline")}</p>
    </main>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
