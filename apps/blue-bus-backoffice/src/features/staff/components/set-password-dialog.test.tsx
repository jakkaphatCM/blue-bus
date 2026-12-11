import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffMember } from "../types";
import { SetPasswordDialog } from "./set-password-dialog";

const member: StaffMember = {
  id: "01HX",
  name: "สมชาย ใจดี",
  email: "somchai@bluebus.local",
  preset: "checker",
  status: "active",
  homeStations: [],
  upcomingTrips: 0,
};

describe("SetPasswordDialog", () => {
  it("R1: the warning is an amber note that describes the dialog", () => {
    const html = renderToStaticMarkup(
      <QueryClientProvider client={new QueryClient()}>
        <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
          <SetPasswordDialog member={member} onClose={() => undefined} onDone={() => undefined} />
        </NextIntlClientProvider>
      </QueryClientProvider>,
    );
    const note = /<div[^>]*data-testid="set-password-warning"[^>]*>/.exec(html)?.[0] ?? "";
    expect(note).toContain('role="note"');
    expect(note).toContain("bg-warn-subtle");
    const id = /\bid="([^"]+)"/.exec(note)?.[1];
    expect(id).toBeTruthy();
    expect(html).toContain(`aria-describedby="${String(id)}"`);
    expect(html).toContain("รหัสเดิมใช้ไม่ได้ทันที และ สมชาย ใจดี จะหลุดจากระบบทุกเครื่อง");
  });
});
