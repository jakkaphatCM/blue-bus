import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

const STEPS = ["search", "seat", "pay", "ticket"] as const;

const ICON_PROPS = {
  className: "mt-0.5 size-6 flex-none text-brand",
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 2,
  strokeLinecap: "round",
  strokeLinejoin: "round",
  "aria-hidden": true,
} as const;

const FEATURES = [
  {
    key: "live",
    icon: (
      <svg {...ICON_PROPS}>
        <path d="M7 4h7a2 2 0 0 1 2 2v7H7a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z" />
        <path d="M4 13v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4M7 17v3M17 17v3" />
      </svg>
    ),
  },
  {
    key: "round",
    icon: (
      <svg {...ICON_PROPS}>
        <path d="M4 7h16M20 7l-3-3M20 7l-3 3M20 17H4M4 17l3-3M4 17l3 3" />
      </svg>
    ),
  },
  {
    key: "cancel",
    icon: (
      <svg {...ICON_PROPS}>
        <path d="M4 12a8 8 0 1 0 2.6-5.9M4 4v4.5h4.5M12 8v4.5l3 1.5" />
      </svg>
    ),
  },
] as const;

/** How booking works, drawn as a bus line with four stops, then what the service offers. */
export function HomeGuide() {
  const t = useTranslations("home");
  return (
    <>
      <section
        aria-labelledby="home-steps"
        className="flex flex-col gap-5 rounded-card border border-line bg-surface p-4 lg:rounded-2xl lg:px-6 lg:py-6"
      >
        <h2 id="home-steps" className="text-heading font-bold text-ink lg:text-center">
          {t("steps.title")}
        </h2>
        <ol className="flex flex-col lg:grid lg:grid-cols-4">
          {STEPS.map((step, index) => {
            const last = index === STEPS.length - 1;
            return (
              <li
                key={step}
                className={cn(
                  "relative flex gap-3.5 pb-6 lg:flex-col lg:items-center lg:gap-3 lg:px-3 lg:pb-0 lg:text-center",
                  {
                    "pb-0": last,
                  },
                )}
              >
                {last ? null : (
                  <span
                    aria-hidden="true"
                    className="absolute top-0 bottom-0 left-3.25 w-0.5 bg-brand-subtle-border lg:top-3.25 lg:bottom-auto lg:left-1/2 lg:h-0.5 lg:w-full"
                  />
                )}
                <span
                  aria-hidden="true"
                  className={cn(
                    "relative flex size-7 flex-none items-center justify-center rounded-full border-2 border-brand bg-surface text-sm font-bold text-brand",
                    last && "bg-brand text-brand-foreground",
                  )}
                >
                  {index + 1}
                </span>
                <div className="flex flex-col gap-0.5">
                  <h3 className="font-bold text-ink">{t(`steps.${step}.title`)}</h3>
                  <p className="text-sm text-balance text-muted">{t(`steps.${step}.body`)}</p>
                </div>
              </li>
            );
          })}
        </ol>
      </section>

      <section aria-labelledby="home-features">
        <h2 id="home-features" className="sr-only">
          {t("features.title")}
        </h2>
        <ul className="grid gap-5 lg:grid-cols-3 lg:gap-8">
          {FEATURES.map(({ key, icon }) => (
            <li key={key} className="flex gap-3">
              {icon}
              <div className="flex flex-col gap-0.5">
                <h3 className="font-bold text-ink">{t(`features.${key}.title`)}</h3>
                <p className="text-sm text-muted">{t(`features.${key}.body`)}</p>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
