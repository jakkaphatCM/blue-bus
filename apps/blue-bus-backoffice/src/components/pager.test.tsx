import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { Pager } from "./pager";

const labels = {
  nav: "หน้า",
  prev: "ก่อนหน้า",
  next: "ถัดไป",
  status: "หน้า 2 จาก 3",
  page: (n: number) => `หน้า ${String(n)}`,
};
const href = (page: number) => `/x?page=${String(page)}`;

describe("Pager", () => {
  it("numbers the pages, marks the current one and collapses gaps", () => {
    const out = renderToStaticMarkup(<Pager page={6} lastPage={12} href={href} labels={labels} />);
    expect(out).toContain('aria-current="page"');
    expect(out.match(/aria-current="page"/g)).toHaveLength(1);
    expect(out).toContain('href="/x?page=5"');
    expect(out).toContain('href="/x?page=12"');
    expect(out).not.toContain('href="/x?page=9"');
    // The gap is three dots, hidden from assistive tech.
    expect(out).toMatch(
      /<span aria-hidden="true" class="[^"]*">(<span class="[^"]*rounded-full[^"]*"><\/span>){3}<\/span>/,
    );
  });
  it("links to the neighbouring pages and shows the status", () => {
    const out = renderToStaticMarkup(<Pager page={2} lastPage={3} href={href} labels={labels} />);
    expect(out).toContain('href="/x?page=1"');
    expect(out).toContain('href="/x?page=3"');
    expect(out).toContain("หน้า 2 จาก 3");
  });
  it("turns the missing neighbour into a disabled, link-less control", () => {
    const first = renderToStaticMarkup(<Pager page={1} lastPage={3} href={href} labels={labels} />);
    expect(first).not.toContain("page=0");
    expect(first).toContain('aria-disabled="true"');
    expect(first).toContain('href="/x?page=2"');
    const last = renderToStaticMarkup(<Pager page={3} lastPage={3} href={href} labels={labels} />);
    expect(last).not.toContain("page=4");
    expect(last).toContain('aria-disabled="true"');
  });
  it("renders nothing for a single page", () => {
    expect(renderToStaticMarkup(<Pager page={1} lastPage={1} href={href} labels={labels} />)).toBe(
      "",
    );
  });
});
