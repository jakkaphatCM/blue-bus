import { NextIntlClientProvider } from "next-intl";
import { type ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import { BusGallery } from "./bus-gallery";
import { BusImageViewer } from "./bus-image-viewer";

const IMAGES = [
  { id: "a", url: "http://localhost:9000/bluebus/buses/a.jpg" },
  { id: "b", url: "http://localhost:9000/bluebus/buses/b.jpg" },
  { id: "c", url: "http://localhost:9000/bluebus/buses/c.jpg" },
];

function render(node: ReactNode): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );
}

/** The opening `<button>` tag named `label`. */
function buttonTag(html: string, label: string): string {
  const tag = new RegExp(`<button[^>]*aria-label="${label}"[^>]*>`).exec(html)?.[0];
  if (!tag) throw new Error(`no button ${label}`);
  return tag;
}

/**
 * At an end the arrow is `aria-disabled`, never `disabled`: a disabled button
 * drops focus to <body>, outside the dialog, and the arrow keys stop working.
 */
function disabled(html: string, label: string): boolean {
  const tag = buttonTag(html, label);
  expect(tag).not.toContain('disabled=""');
  return tag.includes('aria-disabled="true"');
}

function count(html: string, needle: string): number {
  return html.split(needle).length - 1;
}

describe("BusGallery", () => {
  it("renders nothing for an empty list, in either variant", () => {
    expect(render(<BusGallery images={[]} variant="aside" />)).toBe("");
    expect(render(<BusGallery images={[]} variant="strip" />)).toBe("");
  });

  it("aside with 3 images: one large image with the count pill, then 2 thumbnails", () => {
    const html = render(<BusGallery images={IMAGES} variant="aside" />);
    expect(count(html, "<img")).toBe(3);
    expect(count(html, 'data-gallery="large"')).toBe(1);
    expect(count(html, 'data-gallery="thumb"')).toBe(2);
    expect(html).toContain("ดูรูปรถ 3 รูป");
    expect(html).toContain('alt="รูปรถ 1 จาก 3"');
    expect(html).toContain('alt="รูปรถ 3 จาก 3"');
  });

  it("aside with 2 images: large plus one thumbnail", () => {
    const html = render(<BusGallery images={IMAGES.slice(0, 2)} variant="aside" />);
    expect(count(html, 'data-gallery="large"')).toBe(1);
    expect(count(html, 'data-gallery="thumb"')).toBe(1);
    expect(html).toContain("ดูรูปรถ 2 รูป");
  });

  it("aside with 1 image: the large image only, no pill", () => {
    const html = render(<BusGallery images={IMAGES.slice(0, 1)} variant="aside" />);
    expect(count(html, "<img")).toBe(1);
    expect(count(html, 'data-gallery="thumb"')).toBe(0);
    expect(html).not.toContain("ดูรูปรถ 1 รูป");
  });

  it("aside shows at most the large image and 2 thumbnails", () => {
    const four = [...IMAGES, { id: "d", url: "http://localhost:9000/bluebus/buses/d.jpg" }];
    const html = render(<BusGallery images={four} variant="aside" />);
    expect(count(html, "<img")).toBe(3);
    expect(html).toContain("ดูรูปรถ 4 รูป");
  });

  it("strip renders small thumbnails only, then the view button", () => {
    const html = render(<BusGallery images={IMAGES} variant="strip" />);
    expect(count(html, 'data-gallery="thumb"')).toBe(3);
    expect(count(html, 'data-gallery="large"')).toBe(0);
    expect(html).not.toContain("ดูรูปรถ 3 รูป");
    expect(html).toContain(">ดูรูปรถ<");
    expect(html).toContain('alt="รูปรถ 2 จาก 3"');
  });

  it("sizes with rem classes, never a px width attribute", () => {
    for (const variant of ["aside", "strip"] as const) {
      const html = render(<BusGallery images={IMAGES} variant={variant} />);
      expect(html).not.toMatch(/\swidth="/);
      expect(html).not.toMatch(/\[\d+px\]/);
      expect(html).toContain("sizes=");
    }
  });
});

describe("BusImageViewer", () => {
  const noop = () => undefined;

  it("names the shown image and its position", () => {
    const html = render(
      <BusImageViewer
        images={IMAGES}
        index={1}
        onIndex={noop}
        onClose={noop}
        onImageError={noop}
      />,
    );
    expect(html).toContain("รูปรถ 2 จาก 3");
    expect(html).toContain('alt="รูปรถ 2 จาก 3"');
    expect(html).toContain('aria-label="รูปรถ"');
    expect(html).toContain('aria-label="ปิด"');
  });

  it("disables previous at the first image and next at the last", () => {
    const first = render(
      <BusImageViewer
        images={IMAGES}
        index={0}
        onIndex={noop}
        onClose={noop}
        onImageError={noop}
      />,
    );
    expect(disabled(first, "รูปก่อนหน้า")).toBe(true);
    expect(disabled(first, "รูปถัดไป")).toBe(false);
    const last = render(
      <BusImageViewer
        images={IMAGES}
        index={2}
        onIndex={noop}
        onClose={noop}
        onImageError={noop}
      />,
    );
    expect(disabled(last, "รูปถัดไป")).toBe(true);
    expect(disabled(last, "รูปก่อนหน้า")).toBe(false);
  });

  it("marks the current thumbnail", () => {
    const html = render(
      <BusImageViewer
        images={IMAGES}
        index={2}
        onIndex={noop}
        onClose={noop}
        onImageError={noop}
      />,
    );
    expect(count(html, 'aria-current="true"')).toBe(1);
  });
});
