import { useTranslations } from "next-intl";

export function OrDivider() {
  const t = useTranslations("common");
  return (
    <div className="flex items-center gap-3 text-caption text-muted">
      <div className="h-px flex-1 bg-divider" />
      <span>{t("or")}</span>
      <div className="h-px flex-1 bg-divider" />
    </div>
  );
}
