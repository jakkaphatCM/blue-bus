import { RuleTester } from "eslint";
import { describe, it } from "vitest";
import { rule } from "./no-jsx-literal-text.js";

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const tester = new RuleTester({
  languageOptions: { parserOptions: { ecmaFeatures: { jsx: true } } },
});

tester.run("no-jsx-literal-text", rule, {
  valid: [
    { code: '<p>{t("x")}</p>' },
    { code: "<p> · </p>" },
    { code: "<p>→</p>" },
    { code: '<p>{"/"}</p>' },
    { code: "<p>12%</p>" },
    { code: "<p>{`${a}`}</p>" },
    { code: "<Brand>Blue Bus</Brand>", options: [{ allow: ["Blue Bus"] }] },
    { code: '<div className="text-lg" data-testid="seat" />' },
    { code: "<img alt={t('x')} />" },
    { code: '<p>{cond ? t("a") : "·"}</p>' },
    { code: '<p>{a && "12"}</p>' },
    { code: '<p>{"Text" && t("a")}</p>' },
    { code: '<p>{"Hello" ? t("a") : t("b")}</p>' },
    { code: "<img alt={`${a}`} />" },
  ],
  invalid: [
    { code: "<p>Hello</p>", errors: 1 },
    { code: "<p>สวัสดี</p>", errors: 1 },
    { code: '<img alt="Bus" />', errors: 1 },
    { code: '<input placeholder="Email" />', errors: 1 },
    { code: '<button aria-label="Close" />', errors: 1 },
    { code: '<p>{"Hello"}</p>', errors: 1 },
    { code: "<p>{`Hello`}</p>", errors: 1 },
    { code: '<Field label="Name" />', errors: 1 },
    { code: '<p>{cond ? "Yes" : "No"}</p>', errors: 2 },
    { code: '<p>{a && "Text"}</p>', errors: 1 },
    { code: '<p>{a || "Text"}</p>', errors: 1 },
    { code: '<p>{a ?? "Text"}</p>', errors: 1 },
    { code: '<p>{a ? (b && "Deep") : t("x")}</p>', errors: 1 },
    { code: '<img alt={"Bus"} />', errors: 1 },
    { code: "<img alt={`Bus`} />", errors: 1 },
    { code: '<img alt={a ? "Bus" : t("x")} />', errors: 1 },
  ],
});
