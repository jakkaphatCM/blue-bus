// Forbids human-readable literal text in JSX (children and a few attributes):
// it belongs in messages/{th,en}.json. Text without a letter (separators,
// arrows, numbers, "%") is fine. eslint-plugin-react does not support ESLint
// 10, hence this local rule.
const ATTRIBUTES = new Set([
  "alt",
  "title",
  "placeholder",
  "label",
  "aria-label",
  "aria-description",
]);

const hasLetter = (text) => /\p{L}/u.test(text);

export const rule = {
  meta: {
    type: "problem",
    schema: [
      {
        type: "object",
        properties: { allow: { type: "array", items: { type: "string" } } },
        additionalProperties: false,
      },
    ],
    messages: {
      literal: "Move the text {{text}} to the message files (messages/th.json and en.json).",
    },
  },
  create(context) {
    const allow = new Set(context.options[0]?.allow ?? []);
    const check = (node, raw) => {
      const text = raw.trim();
      if (!hasLetter(text) || allow.has(text)) return;
      context.report({ node, messageId: "literal", data: { text: JSON.stringify(text) } });
    };
    return {
      JSXText(node) {
        check(node, node.value);
      },
      JSXExpressionContainer(node) {
        if (node.parent.type !== "JSXElement" && node.parent.type !== "JSXFragment") return;
        const e = node.expression;
        if (e.type === "Literal" && typeof e.value === "string") check(e, e.value);
        else if (e.type === "TemplateLiteral" && e.expressions.length === 0)
          check(e, e.quasis[0].value.cooked ?? "");
      },
      JSXAttribute(node) {
        if (node.name.type !== "JSXIdentifier" || !ATTRIBUTES.has(node.name.name)) return;
        const v = node.value;
        if (v?.type === "Literal" && typeof v.value === "string") check(v, v.value);
      },
    };
  },
};
