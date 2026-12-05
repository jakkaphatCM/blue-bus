import { describe, expect, it } from "vitest";
import { cn } from "./utils";

// The custom @theme tokens in globals.css must be registered with tailwind-merge:
// unknown text-*/shadow-* values are otherwise read as colours and dropped.
describe("cn", () => {
  it("keeps a custom font size when a text colour follows", () => {
    expect(cn("text-caption", "text-ink-muted")).toBe("text-caption text-ink-muted");
    expect(cn("text-lead text-brand")).toBe("text-lead text-brand");
  });

  it("lets a later font size override a custom one, and the reverse", () => {
    expect(cn("text-caption", "text-lead")).toBe("text-lead");
    expect(cn("text-sm", "text-heading")).toBe("text-heading");
    expect(cn("text-display", "text-sm")).toBe("text-sm");
  });

  it("still merges text colours", () => {
    expect(cn("text-ink", "text-brand")).toBe("text-brand");
  });

  it("keeps a custom shadow when a shadow colour follows", () => {
    expect(cn("shadow-bar", "shadow-slate-200")).toBe("shadow-bar shadow-slate-200");
    expect(cn("shadow-bar", "shadow-popover")).toBe("shadow-popover");
  });

  it("keeps the ticket shadow and animations, and lets them override", () => {
    expect(cn("shadow-ticket", "shadow-slate-200")).toBe("shadow-ticket shadow-slate-200");
    expect(cn("animate-ticket-band", "motion-reduce:animate-none")).toBe(
      "animate-ticket-band motion-reduce:animate-none",
    );
    expect(cn("animate-ticket-pulse", "animate-none")).toBe("animate-none");
    expect(cn("animate-spin", "animate-ticket-band")).toBe("animate-ticket-band");
  });

  it("merges custom radius, spacing and container tokens", () => {
    expect(cn("rounded-lg", "rounded-card")).toBe("rounded-card");
    expect(cn("h-touch", "h-10")).toBe("h-10");
    expect(cn("size-4", "size-field")).toBe("size-field");
    expect(cn("max-w-md", "max-w-auth")).toBe("max-w-auth");
  });
});
