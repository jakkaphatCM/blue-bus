import { getTranslations } from "next-intl/server";
import { PageMain } from "@/components/page-main";
import { LoginForm, loginQueryNotice, safeCallbackUrl } from "@/features/auth";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface LoginPageProps {
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("auth.login");
  return { title: t("title") };
}

export async function LoginPage({ searchParams }: LoginPageProps) {
  const query = await searchParams;
  // Only a same-origin path survives; anything else is dropped here and the
  // form falls back to "/" (Review Focus 4).
  const callbackUrl = safeCallbackUrl(firstParam(query.callbackUrl), "") || undefined;
  const notice = loginQueryNotice({
    error: firstParam(query.error),
    reset: firstParam(query.reset),
  });
  return (
    <PageMain className="lg:justify-center">
      <LoginForm callbackUrl={callbackUrl} notice={notice} />
    </PageMain>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default LoginPage;
