import Link from "next/link";
import { useTranslations } from "next-intl";

export function BackToLoginLink() {
  const t = useTranslations("auth.forgot");
  return (
    <Link href="/login" className="inline-flex min-h-touch items-center gap-1.5 self-start text-sm">
      <svg
        width="18"
        height="18"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        <path d="M15 6l-6 6 6 6" />
      </svg>
      {t("backToLogin")}
    </Link>
  );
}
