import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { createRef } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { manifest, verdict } from "../utils/test-check-in";
import type { ScanState } from "../utils/scanner-state";
import type { ScannerMode } from "../utils/scanner-state";
import { ScannerView, type ScannerViewProps } from "./scanner-view";

const TRIP = "01TRIP0000000000000000000A";

function render(over: Partial<ScannerViewProps> = {}): string {
  return renderToStaticMarkup(
    <QueryClientProvider client={new QueryClient()}>
      <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
        <ScannerView
          mode="camera"
          manifest={manifest()}
          state={{ step: "scanning" }}
          viewerId="01ME"
          videoRef={createRef<HTMLVideoElement>()}
          tripId={TRIP}
          onCheckIn={() => undefined}
          onResume={() => undefined}
          onRetry={() => undefined}
          {...over}
        />
      </NextIntlClientProvider>
    </QueryClientProvider>,
  );
}

const sheetOf = (html: string) => /<div[^>]*role="status"[^>]*>.*$/s.exec(html)?.[0] ?? "";
const buttonTag = (html: string, testId: string) =>
  new RegExp(`<button[^>]*data-testid="${testId}"[^>]*>`).exec(html)?.[0] ?? "";

describe("ScannerView camera mode", () => {
  it("scanning: full screen, the top bar, the viewfinder, the hint and the two pills", () => {
    const html = render();
    expect(html).toContain("fixed inset-0 z-50");
    expect(html).toContain("h-dvh");
    expect(html).toMatch(/<video[^>]*object-cover[^>]*>/);
    expect(html).toMatch(/<video[^>]*aria-hidden="true"/);
    expect(html).toContain("08:00 → 20:00");
    expect(html).toContain("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
    expect(html).toContain("เช็กอิน 4/6");
    expect(html).toContain("วาง QR บนตั๋วในกรอบ");
    expect(html).toContain(`href="/staff/trips/${TRIP}"`);
    expect(html).toContain("✕ ปิด");
    expect(html).toContain(`href="/staff/trips/${TRIP}?lookup=1"`);
    expect(html).toContain("⌨ พิมพ์เลขการจอง");
  });

  it("scanning: shows the preparing line instead of the hint while the detector loads", () => {
    const html = render({ preparing: true });
    expect(html).toContain("กำลังเตรียมกล้อง…");
    expect(html).not.toContain("วาง QR บนตั๋วในกรอบ");
  });

  it("scanning: the live region exists but holds no verdict", () => {
    const sheet = sheetOf(render());
    expect(sheet).toContain('aria-live="polite"');
    expect(sheet).not.toContain("verdict-card");
    expect(sheet).not.toContain("สแกนต่อ");
  });

  it("verifying: says so, hides the hint and the pills", () => {
    const html = render({ state: { step: "verifying" } });
    expect(sheetOf(html)).toContain("กำลังตรวจตั๋ว…");
    expect(html).not.toContain("วาง QR บนตั๋วในกรอบ");
    expect(html).not.toContain("✕ ปิด");
    expect(html).not.toContain("พิมพ์เลขการจอง");
  });

  it("valid verdict: the card with ยกเลิก and เช็กอิน", () => {
    const html = render({ state: { step: "verdict", verdict: verdict() } });
    const sheet = sheetOf(html);
    expect(sheet).toContain('data-outcome="valid"');
    expect(sheet).toContain("John Carter");
    expect(sheet).toContain("ยกเลิก");
    expect(sheet).toContain("เช็กอิน</button>");
    expect(sheet).not.toContain("สแกนต่อ");
    expect(buttonTag(sheet, "scanner-check-in")).not.toContain('disabled=""');
    expect(html).not.toContain("✕ ปิด");
  });

  it("checking: both buttons are disabled and busy", () => {
    const html = render({ state: { step: "checking", verdict: verdict() } });
    for (const id of ["scanner-check-in", "scanner-cancel"]) {
      const tag = buttonTag(html, id);
      expect(tag).toContain('disabled=""');
      expect(tag).toContain('aria-busy="true"');
    }
  });

  it("a refusal (already checked in, departed): the server's verdict and only สแกนต่อ", () => {
    for (const outcome of ["already_checked_in", "departed"] as const) {
      const sheet = sheetOf(
        render({
          state: {
            step: "verdict",
            verdict: verdict({
              outcome,
              checkIn: {
                at: "2026-12-07T00:21:00Z",
                staffId: "01X",
                staffName: "สมพร",
                method: "qr",
              },
            }),
          },
        }),
      );
      expect(sheet).toContain(`data-outcome="${outcome}"`);
      expect(sheet).toContain("สแกนต่อ");
      expect(sheet).not.toContain("scanner-check-in");
      expect(sheet).not.toContain("scanner-cancel");
    }
  });

  it("done: the compact card and a full-width สแกนต่อ", () => {
    const state: ScanState = {
      step: "done",
      verdict: verdict({
        outcome: "checked_in",
        checkIn: { at: "2026-12-07T00:21:00Z", staffId: "01ME", staffName: "ฉัน", method: "qr" },
      }),
    };
    const sheet = sheetOf(render({ state }));
    const title = sheet.indexOf("เช็กอินแล้ว");
    const line = sheet.indexOf("John Carter · ที่นั่ง 1C · 07:21");
    const next = sheet.indexOf("สแกนต่อ");
    expect(title).toBeGreaterThan(-1);
    expect(line).toBeGreaterThan(title);
    expect(next).toBeGreaterThan(line);
    expect(sheet).not.toContain("<dl");
    expect(buttonTag(sheet, "scanner-resume")).toContain("w-full");
    expect(sheet).toContain("สแกนต่อ");
  });

  it("error: the translated code, or the generic text for a network failure", () => {
    const network = sheetOf(render({ state: { step: "error", code: null, during: "verify" } }));
    expect(network).toContain("ตรวจตั๋วไม่สำเร็จ ลองสแกนอีกครั้ง");
    expect(network).toContain("สแกนต่อ");
    const coded = sheetOf(
      render({ state: { step: "error", code: "TRIP_NOT_FOUND", during: "verify" } }),
    );
    expect(coded).not.toContain("ตรวจตั๋วไม่สำเร็จ ลองสแกนอีกครั้ง");
    expect(coded).toContain(th.errors.TRIP_NOT_FOUND);
    const checkInFailed = sheetOf(
      render({ state: { step: "error", code: null, during: "checkIn" } }),
    );
    expect(checkInFailed).toContain("เช็กอินไม่สำเร็จ สแกนตั๋วอีกครั้งเพื่อดูสถานะล่าสุด");
    expect(checkInFailed).not.toContain("ตรวจตั๋วไม่สำเร็จ");
    expect(coded).toContain("สแกนต่อ");
  });
});

describe("ScannerView other modes", () => {
  it.each(["denied", "unavailable"] as const)(
    "%s: the C8 card with retry and the lookup link",
    (mode) => {
      const html = render({ mode });
      expect(html).not.toContain("<video");
      expect(html).not.toContain("fixed inset-0");
      expect(html).toContain("‹ 08:00 กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต (บขส. 2)");
      expect(html).toContain(`href="/staff/trips/${TRIP}"`);
      expect(html).toMatch(/<h1[^>]*>สแกน QR<\/h1>/);
      expect(html).toContain("📷");
      expect(html).toContain("ใช้กล้องไม่ได้");
      expect(html).toContain(
        mode === "denied" ? "เบราว์เซอร์ไม่ได้รับอนุญาตให้ใช้กล้อง" : "ไม่พบกล้องบนอุปกรณ์นี้",
      );
      expect(html).toContain("ลองอีกครั้ง");
      expect(html).toContain("ค้นด้วยเลขการจองแทน");
      expect(html).toContain(`href="/staff/trips/${TRIP}?lookup=1"`);
    },
  );

  it.each([
    ["notYet", "เปิดเช็กอิน 06:00"],
    ["closed", "รถออกแล้ว ปิดเช็กอิน"],
    ["cancelled", "ผู้ให้บริการยกเลิกเที่ยวนี้แล้ว"],
  ] as [ScannerMode, string][])("%s: its note and a way back, no retry or lookup", (mode, text) => {
    const html = render({ mode });
    expect(html).toContain(text);
    expect(html).toContain(`href="/staff/trips/${TRIP}"`);
    expect(html).not.toContain("ลองอีกครั้ง");
    expect(html).not.toContain("ค้นด้วยเลขการจองแทน");
    expect(html).not.toContain("<video");
  });

  it("notFound, loadError and loading reuse the Staff trip page texts", () => {
    expect(render({ mode: "notFound", manifest: null })).toContain(th.checkIn.page.notFound);
    const err = render({ mode: "loadError", manifest: null });
    expect(err).toContain(th.checkIn.loadError);
    expect(err).toContain("ลองอีกครั้ง");
    expect(render({ mode: "loading", manifest: null })).toContain('data-testid="scanner-loading"');
  });
});
