import Image from "next/image";

// The artwork's viewBox is 1086x724 (3:2).
const RATIO = 1086 / 724;

/** The Blue Bus logo. Decorative: always sits next to the app name. */
export function BrandMark({ height = 32, className }: { height?: number; className?: string }) {
  return (
    <Image
      src="/brand/blue-bus-logo.svg"
      alt=""
      width={Math.round(height * RATIO)}
      height={height}
      unoptimized
      priority
      className={className}
    />
  );
}
