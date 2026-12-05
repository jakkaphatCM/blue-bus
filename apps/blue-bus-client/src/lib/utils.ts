import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// Mirrors the custom @theme tokens in src/app/globals.css. Keep the two in step:
// tailwind-merge reads an unknown text-*/shadow-* value as a colour and drops it
// when a real colour class follows.
const twMerge = extendTailwindMerge({
  extend: {
    theme: {
      text: ["caption", "lead", "heading", "title", "display"],
      radius: ["field", "card"],
      spacing: ["touch", "field", "header"],
      container: ["auth"],
      shadow: ["bar", "popover", "ticket"],
      animate: ["ticket-band", "ticket-pulse"],
    },
  },
});

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
