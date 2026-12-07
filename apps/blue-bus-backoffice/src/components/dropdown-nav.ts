/** What the list needs to know about an option to move through it. */
export interface NavOption {
  /** The text type-ahead matches and the trigger shows. */
  label: string;
  disabled?: boolean;
}

/** How many options PageUp and PageDown skip. */
export const PAGE_STEP = 10;

/** The first enabled index at or after `from` (`step` 1) or at or before it (`step` -1). */
function enabledFrom(options: readonly NavOption[], from: number, step: 1 | -1): number {
  for (let i = from; i >= 0 && i < options.length; i += step) {
    if (!options[i]?.disabled) return i;
  }
  return -1;
}

/**
 * The option a navigation key moves to from `current` (-1: none active), or
 * null for any other key. Disabled options are skipped; the ends do not wrap,
 * like a native select. When nothing enabled lies that way it stays put.
 */
export function moveIndex(
  options: readonly NavOption[],
  current: number,
  key: string,
): number | null {
  const last = options.length - 1;
  let target: number;
  switch (key) {
    case "ArrowDown":
      target = enabledFrom(options, current + 1, 1);
      break;
    case "ArrowUp":
      target = current < 0 ? enabledFrom(options, last, -1) : enabledFrom(options, current - 1, -1);
      break;
    case "Home":
      target = enabledFrom(options, 0, 1);
      break;
    case "End":
      target = enabledFrom(options, last, -1);
      break;
    case "PageDown":
      target = enabledFrom(options, Math.min(last, current + PAGE_STEP), -1);
      if (target <= current) target = enabledFrom(options, current + 1, 1);
      break;
    case "PageUp":
      target = enabledFrom(options, Math.max(0, current - PAGE_STEP), 1);
      if (target >= current && current >= 0) target = enabledFrom(options, current - 1, -1);
      break;
    default:
      return null;
  }
  return target < 0 ? current : target;
}

/**
 * Type-ahead: the enabled option whose label starts with `query`
 * (case-insensitive), searching forward and wrapping. One letter, or the same
 * letter repeated ("ccc"), starts after `current`, so each press moves on to
 * the next match; a longer query starts at `current`, so typing more letters
 * keeps the option it already matches. -1 when none matches.
 */
export function typeaheadIndex(
  options: readonly NavOption[],
  current: number,
  query: string,
): number {
  const q = query.toLocaleLowerCase();
  const n = options.length;
  if (q === "" || n === 0) return -1;
  const lead = q.charAt(0);
  const same = q === lead.repeat(q.length);
  const needle = same ? lead : q;
  const first = same ? current + 1 : Math.max(current, 0);
  for (let k = 0; k < n; k++) {
    const i = (((first + k) % n) + n) % n;
    const o = options[i];
    if (o && !o.disabled && o.label.toLocaleLowerCase().startsWith(needle)) return i;
  }
  return -1;
}

/** Consecutive options under the same `group` heading, in order. */
export function groupRuns<T extends { group?: string }>(
  options: readonly T[],
): { group: string | undefined; items: { option: T; index: number }[] }[] {
  const runs: { group: string | undefined; items: { option: T; index: number }[] }[] = [];
  options.forEach((option, index) => {
    const tail = runs.at(-1);
    if (tail && tail.group === option.group) tail.items.push({ option, index });
    else runs.push({ group: option.group, items: [{ option, index }] });
  });
  return runs;
}
