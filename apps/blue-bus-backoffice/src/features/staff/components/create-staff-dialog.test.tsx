import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { CreateStaffDialog } from "./create-staff-dialog";

describe("CreateStaffDialog", () => {
  it("opens with a generated password, both presets and the email hint", () => {
    const html = renderToStaticMarkup(
      <QueryClientProvider client={new QueryClient()}>
        <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
          <CreateStaffDialog onClose={() => undefined} onCreated={() => undefined} />
        </NextIntlClientProvider>
      </QueryClientProvider>,
    );
    expect(html).toMatch(
      /data-testid="create-staff-password"[^>]*value="[A-HJ-NP-Za-km-z2-9]{4}-[A-HJ-NP-Za-km-z2-9]{4}-[A-HJ-NP-Za-km-z2-9]{4}"/,
    );
    expect(html).toContain('data-testid="preset-checker"');
    expect(html).toContain('data-testid="preset-supervisor"');
    expect(html).toContain(th.staff.create.emailHint);
  });
});
