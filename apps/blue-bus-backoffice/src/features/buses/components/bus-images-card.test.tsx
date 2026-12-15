import { describe, expect, it } from "vitest";
import type { UploaderSnapshot } from "../hooks/use-bus-image-upload";
import { button, text, unusedBus, withImages, wrap } from "./bus-detail.fixtures";
import { BusImagesCard, BusImagesView } from "./bus-images-card";
import { ConfirmImageDialog } from "./confirm-image-dialog";

const noop = () => undefined;
const idle: UploaderSnapshot = { state: { phase: "idle" }, refused: null };
const file = new File(["abc"], "bus.png", { type: "image/png" });

function view(bus = withImages(2), upload: UploaderSnapshot = idle, switchPending = false) {
  return wrap(
    <BusImagesView
      bus={bus}
      upload={upload}
      switchPending={switchPending}
      switchError={null}
      removeBusy={false}
      onToggleShow={noop}
      onPick={noop}
      onRetry={noop}
      onCancel={noop}
      onDismissRefused={noop}
      onRemove={noop}
    />,
  );
}

const tiles = (html: string) => html.match(/data-testid="bus-image"/g) ?? [];
const addTiles = (html: string) => html.match(/data-testid="bus-image-add"/g) ?? [];
/** The text with the quotes React escapes put back. */
const words = (html: string) => text(html).replaceAll("&quot;", '"');
const switchTag = (html: string) => /<button[^>]*role="switch"[^>]*>/.exec(html)?.[0] ?? "";

describe("BusImagesCard", () => {
  it("shows an empty bus with no image tiles and one add tile", () => {
    const html = wrap(<BusImagesCard bus={unusedBus} />);
    expect(tiles(html)).toHaveLength(0);
    expect(addTiles(html)).toHaveLength(1);
    expect(text(html)).toContain("0 จาก 3 รูป");
    expect(text(html)).toContain("ยังไม่มีรูป เพิ่มรูปได้สูงสุด 3 รูป");
    expect(text(html)).toContain("เพิ่มรูป");
    // The file input is never a tab stop of its own: the add tile opens it.
    expect(html).toMatch(/<input[^>]*type="file"[^>]*hidden=""/);
    expect(html).toContain('accept="image/jpeg,image/png,image/webp"');
  });

  it("lists the images in order with their alt text, the counter and the caption", () => {
    const html = view();
    expect(tiles(html)).toHaveLength(2);
    expect(html).toContain('alt="รูปที่ 1"');
    expect(html).toContain('alt="รูปที่ 2"');
    expect(html.indexOf("u1.jpg")).toBeLessThan(html.indexOf("u2.jpg"));
    expect(text(html)).toContain("2 จาก 3 รูป");
    expect(text(html)).toContain("เรียงตามลำดับที่อัปโหลด รูปที่ 1 แสดงใหญ่ที่สุดในหน้าเลือกที่นั่ง");
    expect(text(html)).toContain("JPEG, PNG หรือ WebP ขนาดไม่เกิน 5 MB · ภาพแนวนอนจะแสดงได้ดีที่สุด");
    expect(addTiles(html)).toHaveLength(1);
  });
});

describe("show-images switch", () => {
  it("is off by default, with the default caption", () => {
    const html = view(withImages(1));
    expect(switchTag(html)).toContain('aria-checked="false"');
    expect(text(html)).toContain("ปิดอยู่ ลูกค้ายังไม่เห็นรูป (ค่าเริ่มต้น)");
  });

  it("reads on when showImages is set", () => {
    const html = view({ ...withImages(1), showImages: true });
    expect(switchTag(html)).toContain('aria-checked="true"');
    expect(text(html)).toContain("เปิดอยู่ ลูกค้าเห็นรูปในหน้าเลือกที่นั่ง");
  });

  it("works with no image and says the customer still sees nothing", () => {
    const html = view({ ...unusedBus, showImages: true });
    expect(switchTag(html)).toContain('aria-checked="true"');
    expect(switchTag(html)).not.toContain('disabled=""');
    expect(text(html)).toContain("เปิดอยู่ แต่ยังไม่มีรูป ลูกค้าจึงยังไม่เห็นอะไร");
  });

  it("is named by its label and described by its caption", () => {
    const html = view();
    const tag = switchTag(html);
    const labelledBy = /aria-labelledby="([^"]+)"/.exec(tag)?.[1] ?? "";
    const describedBy = /aria-describedby="([^"]+)"/.exec(tag)?.[1] ?? "";
    expect(html).toMatch(new RegExp(`id="${labelledBy}"[^>]*>แสดงรูปให้ลูกค้าเห็น`));
    expect(html).toMatch(new RegExp(`id="${describedBy}"[^>]*>ปิดอยู่`));
  });

  it("stays focusable while its own save runs: aria-disabled, never disabled", () => {
    const tag = switchTag(view(withImages(1), idle, true));
    expect(tag).toContain('aria-disabled="true"');
    expect(tag).not.toContain('disabled=""');
  });
});

describe("upload states", () => {
  it("shows a file refused before upload as an inline alert", () => {
    const big = view(withImages(1), { ...idle, refused: { name: "big.png", code: "TOO_LARGE" } });
    expect(words(big)).toContain('ใช้ไฟล์ "big.png" ไม่ได้ ไฟล์ใหญ่เกิน 5 MB');
    const heic = view(withImages(1), {
      ...idle,
      refused: { name: "IMG_2041.HEIC", code: "UNSUPPORTED_TYPE" },
    });
    expect(words(heic)).toContain('ใช้ไฟล์ "IMG_2041.HEIC" ไม่ได้ รองรับเฉพาะ JPEG, PNG หรือ WebP');
  });

  it("shows the progress bar of a new image and disables every other image action", () => {
    const html = view(withImages(2), {
      ...idle,
      state: { phase: "uploading", target: { kind: "add" }, file, fraction: 0.4 },
    });
    expect(html).toMatch(/role="progressbar"[^>]*aria-valuenow="40"/);
    expect(html).toMatch(/role="progressbar"[^>]*aria-valuetext="กำลังอัปโหลด 40%"/);
    expect(text(html)).toContain("กำลังอัปโหลด 40%");
    expect(button(html, "bus-image-cancel")).not.toContain('disabled=""');
    expect(button(html, "bus-image-replace-img1")).toContain('disabled=""');
    expect(button(html, "bus-image-remove-img2")).toContain('disabled=""');
    // 2 images and 1 on its way: the third slot is taken.
    expect(addTiles(html)).toHaveLength(0);
  });

  it("disables the add tile while a replace is running and shows its progress on that image", () => {
    const html = view(withImages(1), {
      ...idle,
      state: {
        phase: "uploading",
        target: { kind: "replace", imageId: "img1" },
        file,
        fraction: 0.75,
      },
    });
    expect(html).toMatch(/role="progressbar"[^>]*aria-valuenow="75"/);
    // The replaced image's tile becomes the pending slot, in place.
    expect(tiles(html)).toHaveLength(0);
    expect(html.match(/data-testid="bus-image-pending"/g)).toHaveLength(1);
    // aria-disabled, not disabled: a focused tile keeps its focus while the upload runs.
    expect(button(html, "bus-image-add")).toContain('aria-disabled="true"');
    expect(button(html, "bus-image-add")).not.toContain('disabled=""');
  });

  it("names the progress after its visible label while checking and attaching", () => {
    const checking = view(withImages(1), {
      ...idle,
      state: { phase: "checking", target: { kind: "add" }, file },
    });
    expect(checking).toMatch(/role="progressbar"[^>]*aria-valuetext="กำลังอัปโหลด 0%"/);
    const attaching = view(withImages(1), {
      ...idle,
      state: { phase: "attaching", target: { kind: "add" }, file },
    });
    expect(attaching).toMatch(/role="progressbar"[^>]*aria-valuetext="กำลังบันทึกรูป"/);
  });

  it("shows a failed upload with its translated reason, ลองใหม่ and ยกเลิก", () => {
    const html = view(withImages(1), {
      ...idle,
      state: {
        phase: "failed",
        target: { kind: "add" },
        file,
        error: { status: 503, code: "STORAGE_UNAVAILABLE", fields: [] },
      },
    });
    expect(text(html)).toContain("อัปโหลดไม่สำเร็จ เชื่อมต่อที่เก็บไฟล์ไม่ได้ชั่วคราว");
    expect(button(html, "bus-image-retry")).not.toBe("");
    expect(button(html, "bus-image-cancel")).not.toBe("");
    // A failure blocks nothing: the add tile for the third slot stays.
    expect(addTiles(html)).toHaveLength(1);
    expect(button(html, "bus-image-add")).not.toContain('disabled=""');
    expect(button(html, "bus-image-add")).not.toContain('aria-disabled="true"');
  });

  it("names every server refusal", () => {
    for (const [code, words] of [
      ["BUS_IMAGE_INVALID", "ไฟล์นี้ไม่ใช่รูปที่รองรับ หรือใหญ่เกิน 5 MB"],
      ["BUS_IMAGE_LIMIT", "รถคันนี้มีรูปครบ 3 รูปแล้ว"],
      ["BUS_IMAGE_UPLOAD_NOT_FOUND", "ไฟล์ที่อัปโหลดหมดอายุ ลองใหม่อีกครั้ง"],
      ["BUS_IMAGE_NOT_FOUND", "รูปนี้ถูกลบไปแล้ว"],
    ] as const) {
      const html = view(withImages(1), {
        ...idle,
        state: {
          phase: "failed",
          target: { kind: "replace", imageId: "img1" },
          file,
          error: { status: 409, code, fields: [] },
        },
      });
      expect(text(html)).toContain(`อัปโหลดไม่สำเร็จ ${words}`);
    }
  });
});

describe("a full bus", () => {
  it("has no add tile, offers replace on each image and says it is full", () => {
    const html = view(withImages(3));
    expect(addTiles(html)).toHaveLength(0);
    expect(tiles(html)).toHaveLength(3);
    for (const id of ["img1", "img2", "img3"]) {
      expect(button(html, `bus-image-replace-${id}`)).not.toContain('disabled=""');
      expect(button(html, `bus-image-remove-${id}`)).not.toContain('disabled=""');
    }
    expect(text(html)).toContain("3 จาก 3 รูป");
    expect(text(html)).toContain("ครบ 3 รูปแล้ว ถ้าจะใช้รูปอื่น ให้เปลี่ยนหรือลบรูปเดิม");
    expect(text(html)).not.toContain("JPEG, PNG หรือ WebP ขนาดไม่เกิน 5 MB");
  });
});

describe("keyboard", () => {
  it("makes every control a native button with an accessible name; only the heading has tabindex=-1", () => {
    for (const html of [
      view(withImages(2)),
      view(withImages(1), {
        ...idle,
        state: {
          phase: "failed",
          target: { kind: "add" },
          file,
          error: { status: 503, code: "STORAGE_UNAVAILABLE", fields: [] },
        },
      }),
    ]) {
      // The heading is the focus fallback when a focused control goes away; it is no tab stop.
      expect(html.match(/tabindex="-1"/g)).toHaveLength(1);
      expect(html).toMatch(
        /<h2[^>]*id="bus-images-title"[^>]*tabindex="-1"|<h2[^>]*tabindex="-1"[^>]*id="bus-images-title"/,
      );
      const buttons = html.match(/<button[^>]*>[\s\S]*?<\/button>/g) ?? [];
      expect(buttons.length).toBeGreaterThan(3);
      for (const b of buttons) {
        const named = /aria-label="[^"]+"|aria-labelledby="[^"]+"/.test(b) || text(b).trim() !== "";
        expect(named, b).toBe(true);
      }
    }
  });

  it("names replace and remove after their image", () => {
    const html = view(withImages(2));
    expect(button(html, "bus-image-replace-img2")).toContain('aria-label="เปลี่ยนรูปที่ 2"');
    expect(button(html, "bus-image-remove-img2")).toContain('aria-label="ลบรูปที่ 2"');
  });
});

describe("ConfirmImageDialog", () => {
  const bus = withImages(3);
  const at = (n: number) => {
    const image = bus.images[n - 1];
    if (!image) throw new Error("fixture");
    return image;
  };
  const dialog = (n: number) =>
    wrap(
      <ConfirmImageDialog
        image={at(n)}
        count={bus.images.length}
        onConfirm={() => Promise.resolve()}
        onClose={noop}
      />,
    );

  it("asks to delete image 2 and says image 3 moves up", () => {
    const html = dialog(2);
    expect(html).toContain('data-testid="bus-image-remove-dialog"');
    expect(text(html)).toContain("ลบรูปที่ 2?");
    expect(text(html)).toContain("ลูกค้าจะไม่เห็นรูปนี้อีก รูปที่ 3 จะเลื่อนขึ้นมาเป็นรูปที่ 2");
    expect(html).toContain(at(2).url);
    expect(text(html)).toContain("ลบรูป");
    expect(text(html)).toContain("ยกเลิก");
  });

  it("says nothing moves when the last image goes", () => {
    const last = text(dialog(3));
    expect(last).toContain("ลูกค้าจะไม่เห็นรูปนี้อีก");
    expect(last).not.toContain("เลื่อนขึ้นมา");
  });

  it("says both later images move up when image 1 goes", () => {
    expect(text(dialog(1))).toContain("รูปที่ 2–3 จะเลื่อนขึ้นมาหนึ่งลำดับ");
  });
});
