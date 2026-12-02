import { useTranslations } from "next-intl";

export interface AccountSummaryProps {
  name: string;
  email: string;
}

/** /account placeholder: the signed-in user's name and email. */
export function AccountSummary({ name, email }: AccountSummaryProps) {
  const t = useTranslations("auth.account");
  return (
    <>
      <h1 className="text-title font-bold">{t("title")}</h1>
      <section className="flex flex-col gap-4 rounded-card border border-line bg-surface p-5">
        <div className="flex flex-col gap-0.5">
          <span className="text-caption text-muted">{t("name")}</span>
          <span className="font-medium">{name}</span>
        </div>
        <div className="h-px bg-line" />
        <div className="flex flex-col gap-0.5">
          <span className="text-caption text-muted">{t("email")}</span>
          <span className="font-medium break-all">{email}</span>
        </div>
      </section>
      <p className="rounded-field border border-dashed border-line-strong px-3.5 py-3 text-caption leading-relaxed text-muted">
        {t("comingSoon")}
      </p>
    </>
  );
}
