import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import type { StaffMember } from "../types";
import type { AccountAction } from "../utils/account";
import { ConfirmStatusDialog } from "./confirm-status-dialog";

const member: StaffMember = {
  id: "01HX",
  name: "สมชาย ใจดี",
  email: "somchai@bluebus.local",
  preset: "checker",
  status: "active",
  homeStations: [],
  upcomingTrips: 0,
};

function render(action: AccountAction, m: StaffMember) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <ConfirmStatusDialog
        action={action}
        member={m}
        onConfirm={() => Promise.resolve()}
        onClose={() => undefined}
      />
    </NextIntlClientProvider>,
  );
}

// The account card captures the action when it opens the dialog. A successful
// deactivate writes the inactive member into the cache before the dialog
// closes, so the dialog must follow its action, never the member's live status.
describe("ConfirmStatusDialog", () => {
  it("stays the deactivate dialog after the member reads inactive", () => {
    const html = render("deactivate", { ...member, status: "inactive" });
    expect(html).toContain('data-testid="deactivate-dialog"');
    expect(html).toContain("ปิดบัญชี สมชาย ใจดี ไหม");
    expect(html).toContain('data-testid="deactivate-confirm"');
    expect(html).not.toContain('data-testid="activate-dialog"');
  });
  it("stays the activate dialog after the member reads active", () => {
    const html = render("activate", member);
    expect(html).toContain('data-testid="activate-dialog"');
    expect(html).toContain("เปิดใช้งาน สมชาย ใจดี อีกครั้งไหม");
    expect(html).not.toContain('data-testid="deactivate-confirm"');
  });
});
