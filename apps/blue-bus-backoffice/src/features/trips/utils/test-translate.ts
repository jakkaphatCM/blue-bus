import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import type { Translate } from "./timetable";

function lookup(messages: unknown, key: string): string {
  let cur: unknown = messages;
  for (const part of key.split(".")) {
    cur = (cur as Record<string, unknown> | undefined)?.[part];
  }
  if (typeof cur !== "string") throw new Error(`missing message ${key}`);
  return cur;
}

function make(messages: unknown): Translate {
  return (key, values) =>
    lookup(messages, key).replace(/\{(\w+)\}/g, (_, name: string) => String(values?.[name] ?? ""));
}

/** A `t` backed by the real catalogs, for helper tests. */
export const tTh = make(th);
export const tEn = make(en);
