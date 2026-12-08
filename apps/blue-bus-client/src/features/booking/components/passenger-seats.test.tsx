import { NextIntlClientProvider } from "next-intl";
import type { ReactNode } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { FormProvider, useForm } from "react-hook-form";
import { describe, expect, it } from "vitest";
import messages from "../../../../messages/th.json";
import type { CheckoutValues } from "../utils/passenger-schema";
import { PassengerFields } from "./passenger-fields";
import { PassengerList } from "./passenger-list";

function Form({ children }: { children: ReactNode }) {
  const form = useForm<CheckoutValues>({
    defaultValues: {
      passengers: [{ fullName: "", idType: "national_id", idNumber: "" }],
      contact: { phone: "", email: "" },
    },
  });
  return <FormProvider {...form}>{children}</FormProvider>;
}

function render(node: ReactNode): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages}>
      {node}
    </NextIntlClientProvider>,
  );
}

/** The text of every seat chip (the visually hidden "ที่นั่ง" dropped). */
function chips(html: string): string[] {
  return [...html.matchAll(/<span class="sr-only">ที่นั่ง <\/span>([^<]*)<\/span>/g)].map(
    (m) => m[1] ?? "",
  );
}

describe("passenger seats at checkout", () => {
  it("fill step: a round-trip passenger's chip names each leg", () => {
    const html = render(
      <Form>
        <PassengerFields index={0} seatNos={["10C", "10C"]} />
      </Form>,
    );
    expect(chips(html)).toEqual(["ไป 10C · กลับ 10C"]);
    // The desktop label carries the same text.
    expect(html).toContain("ไป 10C · กลับ 10C</span>");
  });

  it("fill step: one leg keeps the bare seat", () => {
    const html = render(
      <Form>
        <PassengerFields index={0} seatNos={["10C"]} />
      </Form>,
    );
    expect(chips(html)).toEqual(["10C"]);
    expect(html).not.toContain("ไป 10C");
  });

  it("review list: one chip per leg, each named", () => {
    const two = render(
      <PassengerList items={[{ key: "0", seatNos: ["10C", "10C"], name: "A" }]} />,
    );
    expect(chips(two)).toEqual(["ไป 10C", "กลับ 10C"]);
    const one = render(<PassengerList items={[{ key: "0", seatNos: ["6A"], name: "A" }]} />);
    expect(chips(one)).toEqual(["6A"]);
  });
});
