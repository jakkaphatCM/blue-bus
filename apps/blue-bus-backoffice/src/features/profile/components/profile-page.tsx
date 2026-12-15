"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useMe } from "../api/profile-api";
import { PasswordCard } from "./password-card";
import { ProfileForm } from "./profile-form";

/** Profile page (/admin/profile, /staff/profile): the signed-in user's profile card and password card. */
export function ProfilePage() {
  const t = useTranslations("profile.page");
  const me = useMe();

  let body;
  if (me.data) {
    body = (
      <>
        <ProfileForm user={me.data} />
        <PasswordCard />
      </>
    );
  } else if (me.isError) {
    body = (
      <Alert tone="error" data-testid="profile-error" className="items-center">
        <span className="flex flex-wrap items-center justify-between gap-3">
          <span>{t("loadError")}</span>
          <Button
            intent="outline"
            size="sm"
            onClick={() => {
              void me.refetch();
            }}
          >
            {t("retry")}
          </Button>
        </span>
      </Alert>
    );
  } else {
    body = (
      <div
        role="status"
        aria-busy="true"
        data-testid="profile-loading"
        className="flex flex-col gap-4"
      >
        <span className="sr-only">{t("loading")}</span>
        <div className="h-72 animate-pulse rounded-card border border-line bg-surface" />
        <div className="h-48 animate-pulse rounded-card border border-line bg-surface" />
      </div>
    );
  }

  return (
    <div className="flex w-full max-w-2xl flex-col gap-6">
      <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
      {body}
    </div>
  );
}
