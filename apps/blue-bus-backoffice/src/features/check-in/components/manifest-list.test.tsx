import type * as NextIntl from "next-intl";
import { isValidElement, type ReactElement, type ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import type { ManifestRow } from "../types";
import { manifestRows } from "../utils/test-check-in";
import { ManifestList, type ManifestListProps } from "./manifest-list";
import { CheckInSummary } from "./check-in-summary";

// next-intl hooks need a provider; the components are stateless, so serve the real Thai
// messages through plain functions and walk the element tree to click.
vi.mock("next-intl", async () => {
  const actual = await vi.importActual<Record<string, unknown>>("next-intl");
  return {
    ...actual,
    useLocale: () => "th",
    useTranslations: (namespace: string) =>
      (actual as typeof NextIntl).createTranslator({
        locale: "th",
        messages: th,
        namespace: namespace as never,
      }),
  };
});

function props(over: Partial<ManifestListProps> = {}): ManifestListProps {
  return {
    rows: manifestRows(),
    query: "",
    onQuery: () => undefined,
    viewerId: "01STAFF",
    canCheckIn: true,
    busyTicketId: null,
    onCheckIn: () => undefined,
    ...over,
  };
}

const html = (p: ManifestListProps) => renderToStaticMarkup(<ManifestList {...p} />);
const count = (s: string, needle: string) => s.split(needle).length - 1;

/** Expand function components until host elements remain, collecting those matching `testId`. */
function findByTestId(node: ReactNode, testId: string, out: ReactElement[] = []): ReactElement[] {
  if (Array.isArray(node)) {
    node.forEach((n) => findByTestId(n as ReactNode, testId, out));
  } else if (isValidElement(node)) {
    const el = node as ReactElement<{ children?: ReactNode; "data-testid"?: string }>;
    if (el.props["data-testid"] === testId) out.push(el);
    if (typeof el.type === "function") {
      const render = el.type as (p: unknown) => ReactNode;
      findByTestId(render(el.props), testId, out);
    } else {
      findByTestId(el.props.children, testId, out);
    }
  }
  return out;
}

describe("ManifestList", () => {
  it("narrows to one row for the query 1c", () => {
    const out = html(props({ query: "1c" }));
    expect(count(out, '<tr data-testid="manifest-row"')).toBe(1);
    expect(out).toContain("John Carter");
    expect(out).not.toContain("สมชาย");
  });

  it("says no match when the query finds nothing", () => {
    expect(html(props({ query: "zzz" }))).toContain("ไม่พบผู้โดยสารที่ค้นหา");
  });

  it("says so when the trip has no passengers", () => {
    expect(html(props({ rows: [] }))).toContain("ไม่มีผู้โดยสารในเที่ยวนี้");
  });

  it("shows a check-in button only for unchecked rows (two of six, in card and table)", () => {
    expect(count(html(props()), "manifest-check-in")).toBe(4);
  });

  it("shows no check-in buttons when canCheckIn is false", () => {
    expect(html(props({ canCheckIn: false }))).not.toContain("manifest-check-in");
  });

  it("shows the later-cancel text and no button for a cancelled, checked-in row", () => {
    const rows = manifestRows().filter((r) => r.seatNo === "10A");
    const out = html(props({ rows }));
    expect(out).toContain("การจองถูกยกเลิกภายหลัง");
    expect(out).not.toContain("manifest-check-in");
  });

  it("shows ✓ time on mobile and the staff and method on desktop", () => {
    const out = html(props({ rows: manifestRows().slice(0, 1), viewerId: "01STAFF" }));
    expect(out).toContain("✓ 06:42");
    expect(out).toContain("✓ 06:42 · คุณ (QR)");
  });

  it("disables and marks busy the button of the ticket in flight", () => {
    const out = html(props({ busyTicketId: "01TICKET1C" }));
    expect(out).toMatch(
      /<button[^>]*aria-busy="true"[^>]*disabled=""|<button[^>]*disabled=""[^>]*aria-busy="true"/,
    );
  });

  it("renders the mobile rows as one divided card", () => {
    const out = html(props());
    expect(count(out, "<ul")).toBe(1);
    expect(out).toMatch(/<ul class="[^"]*divide-y[^"]*rounded-card[^"]*"/);
    expect(count(out, '<li data-testid="manifest-row"')).toBe(6);
  });

  it("starts the search box with a hidden search icon", () => {
    expect(html(props())).toContain('<span aria-hidden="true"');
    expect(html(props())).toContain("⌕");
  });

  it("draws the buttons as grey outlines before the window opens, primary otherwise", () => {
    const button = (p: Partial<ManifestListProps>) =>
      /<button[^>]*data-testid="manifest-check-in"[^>]*>/.exec(html(props(p)))?.[0] ?? "";
    expect(button({ disabled: true })).toContain("border-line-strong");
    expect(button({ disabled: true })).not.toContain("bg-brand");
    expect(button({})).toContain("bg-brand");
    // A check-in in flight waits every button but keeps it primary.
    expect(button({ waiting: true })).toContain("bg-brand");
    expect(button({ waiting: true })).toContain('disabled=""');
  });

  it("calls onCheckIn with the row when the button is clicked", () => {
    const onCheckIn = vi.fn<(row: ManifestRow) => void>();
    const tree = ManifestList(props({ onCheckIn }));
    const buttons = findByTestId(tree, "manifest-check-in");
    expect(buttons.length).toBeGreaterThan(0);
    (buttons[0]?.props as { onClick: () => void }).onClick();
    expect(onCheckIn).toHaveBeenCalledTimes(1);
    expect(onCheckIn.mock.calls[0]?.[0].seatNo).toBe("1C");
  });

  it("hides the search box when the manifest has no rows", () => {
    expect(findByTestId(ManifestList(props({ rows: [] })), "manifest-search")).toHaveLength(0);
  });

  it("reports the typed query", () => {
    const onQuery = vi.fn<(q: string) => void>();
    const inputs = findByTestId(ManifestList(props({ onQuery })), "manifest-search");
    (inputs[0]?.props as { onChange: (e: { target: { value: string } }) => void }).onChange({
      target: { value: "p4d" },
    });
    expect(onQuery).toHaveBeenCalledWith("p4d");
  });
});

describe("CheckInSummary", () => {
  it("shows done / total and the progress", () => {
    const out = renderToStaticMarkup(<CheckInSummary checkedIn={12} total={18} />);
    expect(out).toContain("12</b>");
    expect(out).toContain("/ 18 คนเช็กอินแล้ว");
    expect(out).toContain("width:67%");
  });
});
