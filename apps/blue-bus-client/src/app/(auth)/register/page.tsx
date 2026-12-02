import { getTranslations } from "next-intl/server";
import { PageMain } from "@/components/page-main";
import { RegisterForm, safeCallbackUrl } from "@/features/auth";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface RegisterPageProps {
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("auth.register");
  return { title: t("title") };
}

export async function RegisterPage({ searchParams }: RegisterPageProps) {
  const query = await searchParams;
  const callbackUrl = safeCallbackUrl(firstParam(query.callbackUrl), "") || undefined;
  return (
    <PageMain className="gap-5 py-7 lg:justify-center">
      <RegisterForm callbackUrl={callbackUrl} />
    </PageMain>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default RegisterPage;
