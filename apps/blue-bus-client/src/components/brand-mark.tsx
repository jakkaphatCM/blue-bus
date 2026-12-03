import Image from "next/image";

// The artwork's viewBox is 1086x724 (3:2).
const RATIO = 1086 / 724;

/** The Blue Bus logo. Decorative: always sits next to the app name. */
export function BrandMark({
  height = 32,
  tone = "default",
  className,
}: {
  height?: number;
  /** "light" is the white-on-navy variant for dark panels. */
  tone?: "default" | "light";
  className?: string;
}) {
  return (
    <Image
      src={tone === "light" ? "/brand/blue-bus-logo-light.svg" : "/brand/blue-bus-logo.svg"}
      alt=""
      width={Math.round(height * RATIO)}
      height={height}
      unoptimized
      priority
      // The attributes set the intrinsic size; rendered size is rem so the logo
      // scales with the root font size like the rest of the UI.
      style={{ height: `${String(height / 16)}rem`, width: "auto" }}
      className={className}
    />
  );
}
