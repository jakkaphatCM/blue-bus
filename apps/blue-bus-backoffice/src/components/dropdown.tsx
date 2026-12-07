"use client";

import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
  type Ref,
} from "react";
import { cn } from "@/lib/utils";
import { groupRuns, moveIndex, typeaheadIndex } from "./dropdown-nav";

export interface DropdownOption {
  value: string;
  /** The text the trigger shows and type-ahead matches. */
  label: string;
  /** What the menu row shows; the label when absent. */
  content?: ReactNode;
  /** Heading of the run of options this one belongs to. */
  group?: string;
  disabled?: boolean;
}

export interface DropdownProps {
  /** Id of the trigger, for a `<label htmlFor>`. */
  id?: string;
  value: string;
  options: readonly DropdownOption[];
  onChange: (value: string) => void;
  /** Called when focus leaves the trigger (react-hook-form's `onBlur`). */
  onBlur?: () => void;
  /** Shown, muted, while `value` matches no option. */
  placeholder?: string;
  "aria-label"?: string;
  "aria-labelledby"?: string;
  "aria-describedby"?: string;
  "aria-invalid"?: boolean;
  /** On the trigger; each option gets `<testid>-option-<value>`. */
  "data-testid"?: string;
  disabled?: boolean;
  /** Classes of the trigger (height, text size). */
  className?: string;
  /** Classes of the wrapper (width, margins). */
  wrapperClassName?: string;
  ref?: Ref<HTMLButtonElement>;
}

/** Most the menu grows before it scrolls, in px. */
const MENU_MAX_HEIGHT = 320;
/** Space kept between the menu and the trigger, and the menu and the viewport edge. */
const GAP = 4;
const EDGE = 8;
/** Type-ahead forgets what was typed after this pause, like a native select. */
const TYPEAHEAD_RESET_MS = 500;

function Chevron({ open }: { open: boolean }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={cn(
        "pointer-events-none size-4 flex-none text-muted transition-transform",
        open && "rotate-180",
      )}
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

function Check() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.25"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4 flex-none text-brand"
    >
      <path d="M5 12.5l4.5 4.5L19 7.5" />
    </svg>
  );
}

/**
 * A select-only combobox (WAI-ARIA APG) drawn by us instead of the OS menu:
 * the trigger keeps focus and points at the active option with
 * `aria-activedescendant`. Keys work like a native select: arrows, Home/End,
 * PageUp/PageDown, Enter or Space to pick, Esc to close (without closing a
 * dialog around it), Tab to move on, and type-ahead. The menu is a manual
 * popover, so it sits in the top layer and is never clipped by a scrolling
 * dialog; it opens below the trigger, or above when there is more room there.
 */
export function Dropdown({
  id,
  value,
  options,
  onChange,
  onBlur,
  placeholder,
  "aria-label": ariaLabel,
  "aria-labelledby": ariaLabelledBy,
  "aria-describedby": ariaDescribedBy,
  "aria-invalid": ariaInvalid,
  "data-testid": testId,
  disabled,
  className,
  wrapperClassName,
  ref,
}: DropdownProps) {
  const autoId = useId();
  const triggerId = id ?? `${autoId}-trigger`;
  const listId = `${autoId}-list`;
  const optionId = (i: number) => `${autoId}-opt-${String(i)}`;
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement | null>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const typed = useRef({ text: "", at: 0 });
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);

  const selected = options.findIndex((o) => o.value === value);
  const current = selected >= 0 ? options[selected] : undefined;

  const show = useCallback(
    (index?: number) => {
      setActive(index ?? (selected >= 0 ? selected : (moveIndex(options, -1, "Home") ?? -1)));
      setOpen(true);
    },
    [options, selected],
  );
  const close = useCallback(() => {
    setOpen(false);
    typed.current = { text: "", at: 0 };
  }, []);
  const pick = (index: number) => {
    const option = options[index];
    if (!option || option.disabled) return;
    close();
    if (option.value !== value) onChange(option.value);
  };

  // Top layer + placement: below the trigger, or above it when that has more room.
  const place = useCallback(() => {
    const trigger = triggerRef.current;
    const list = listRef.current;
    if (!trigger || !list) return;
    const r = trigger.getBoundingClientRect();
    const below = window.innerHeight - r.bottom - GAP - EDGE;
    const above = r.top - GAP - EDGE;
    const natural = Math.min(list.scrollHeight, MENU_MAX_HEIGHT);
    const up = below < natural && above > below;
    list.style.minWidth = `${String(r.width)}px`;
    list.style.maxHeight = `${String(Math.max(0, Math.min(MENU_MAX_HEIGHT, up ? above : below)))}px`;
    const left = Math.min(r.left, window.innerWidth - EDGE - list.offsetWidth);
    list.style.left = `${String(Math.max(EDGE, left))}px`;
    list.style.top = `${String(up ? r.top - GAP - list.offsetHeight : r.bottom + GAP)}px`;
  }, []);

  useLayoutEffect(() => {
    const list = listRef.current;
    if (!open || !list) return;
    if (typeof list.showPopover === "function" && !list.matches(":popover-open")) {
      list.showPopover();
    }
    place();
    const onMove = () => {
      place();
    };
    window.addEventListener("resize", onMove);
    window.addEventListener("scroll", onMove, true);
    return () => {
      window.removeEventListener("resize", onMove);
      window.removeEventListener("scroll", onMove, true);
    };
  }, [open, place]);

  // A press outside closes it (Safari does not focus a clicked button, so blur alone is not enough).
  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) close();
    };
    document.addEventListener("pointerdown", onDown);
    return () => {
      document.removeEventListener("pointerdown", onDown);
    };
  }, [open, close]);

  // Keep the active option in view.
  useEffect(() => {
    if (!open || active < 0) return;
    document
      .getElementById(`${autoId}-opt-${String(active)}`)
      ?.scrollIntoView({ block: "nearest" });
  }, [open, active, autoId]);

  const typeahead = (char: string) => {
    const now = Date.now();
    const text = now - typed.current.at > TYPEAHEAD_RESET_MS ? char : typed.current.text + char;
    typed.current = { text, at: now };
    const from = open ? active : selected;
    const hit = typeaheadIndex(options, from, text);
    if (hit >= 0) show(hit);
    else if (!open) show();
  };

  const onKeyDown = (e: KeyboardEvent<HTMLButtonElement>) => {
    const { key } = e;
    const typing = Date.now() - typed.current.at <= TYPEAHEAD_RESET_MS && typed.current.text !== "";
    if (!open) {
      if (key === "ArrowDown" || key === "ArrowUp" || key === "Enter" || key === " ") {
        e.preventDefault();
        show();
      } else if (key === "Home" || key === "End") {
        e.preventDefault();
        show(moveIndex(options, -1, key) ?? -1);
      } else if (key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey && key !== " ") {
        e.preventDefault();
        typeahead(key);
      }
      return;
    }
    if (key === "Escape") {
      // Close the menu only, not a dialog it sits in.
      e.preventDefault();
      e.stopPropagation();
      close();
    } else if (key === "Tab") {
      close();
    } else if (key === "Enter" || (key === " " && !typing) || (key === "ArrowUp" && e.altKey)) {
      e.preventDefault();
      pick(active);
    } else if (key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault();
      typeahead(key);
    } else {
      const next = moveIndex(options, active, key);
      if (next !== null) {
        e.preventDefault();
        setActive(next);
      }
    }
  };

  return (
    <div ref={rootRef} className={cn("relative", wrapperClassName)}>
      <button
        ref={(el) => {
          triggerRef.current = el;
          if (typeof ref === "function") ref(el);
          else if (ref) ref.current = el;
        }}
        id={triggerId}
        type="button"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        aria-activedescendant={open && active >= 0 ? optionId(active) : undefined}
        aria-label={ariaLabel}
        aria-labelledby={ariaLabelledBy}
        aria-describedby={ariaDescribedBy}
        aria-invalid={ariaInvalid}
        data-testid={testId}
        disabled={disabled}
        onClick={(e) => {
          if (open) {
            close();
          } else {
            e.currentTarget.focus();
            show();
          }
        }}
        onKeyDown={onKeyDown}
        onBlur={(e) => {
          if (!rootRef.current?.contains(e.relatedTarget)) close();
          onBlur?.();
        }}
        className={cn(
          "flex h-field w-full items-center gap-2 rounded-field border border-line-strong bg-surface pr-3 pl-3.5 text-left text-base text-ink hover:border-muted focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand disabled:cursor-not-allowed disabled:bg-page disabled:text-muted disabled:opacity-60 aria-invalid:border-danger-strong max-md:min-h-touch",
          open && "border-brand",
          className,
        )}
      >
        <span className={cn("min-w-0 flex-1 truncate", !current && "text-muted")}>
          {current?.label ?? placeholder ?? ""}
        </span>
        <Chevron open={open} />
      </button>
      {open ? (
        <div
          ref={listRef}
          id={listId}
          role="listbox"
          popover="manual"
          aria-label={ariaLabelledBy ? undefined : ariaLabel}
          aria-labelledby={ariaLabelledBy ?? (ariaLabel ? undefined : triggerId)}
          data-testid={testId ? `${testId}-menu` : undefined}
          // Keep focus on the trigger while the pointer picks an option.
          onPointerDown={(e) => {
            e.preventDefault();
          }}
          className="fixed inset-auto m-0 flex max-w-[min(36rem,calc(100vw-1rem))] animate-fade-in flex-col gap-px overflow-y-auto overscroll-contain rounded-card border border-line bg-surface p-1.5 text-ink shadow-xl"
        >
          {groupRuns(options).map((run, r) => {
            const rows = run.items.map(({ option, index }) => {
              const isSelected = index === selected;
              return (
                // Focus stays on the trigger (aria-activedescendant); the trigger handles the keys.
                // eslint-disable-next-line jsx-a11y/click-events-have-key-events
                <div
                  key={option.value}
                  id={optionId(index)}
                  role="option"
                  tabIndex={-1}
                  aria-selected={isSelected}
                  aria-disabled={option.disabled ? true : undefined}
                  data-testid={testId ? `${testId}-option-${option.value}` : undefined}
                  onPointerMove={() => {
                    if (!option.disabled && index !== active) setActive(index);
                  }}
                  onClick={() => {
                    pick(index);
                  }}
                  className={cn(
                    "flex min-h-10 flex-none items-center gap-3 rounded-lg px-3 py-2 text-sm leading-snug max-md:min-h-touch",
                    option.disabled
                      ? "cursor-not-allowed text-disabled"
                      : "cursor-pointer text-ink-soft",
                    index === active && !option.disabled && "bg-brand-subtle text-ink",
                    isSelected && "font-semibold text-brand-subtle-foreground",
                  )}
                >
                  <span className="min-w-0 flex-1">{option.content ?? option.label}</span>
                  {isSelected ? (
                    <Check />
                  ) : (
                    <span aria-hidden="true" className="size-4 flex-none" />
                  )}
                </div>
              );
            });
            if (run.group === undefined) return rows;
            const headId = `${autoId}-grp-${String(r)}`;
            return (
              <div
                key={headId}
                role="group"
                aria-labelledby={headId}
                className="flex flex-col gap-px"
              >
                <div
                  id={headId}
                  className={cn(
                    "px-3 pt-2 pb-1 text-xs font-semibold text-faint",
                    r > 0 && "mt-1 border-t border-line pt-2.5",
                  )}
                >
                  {run.group}
                </div>
                {rows}
              </div>
            );
          })}
        </div>
      ) : null}
    </div>
  );
}
