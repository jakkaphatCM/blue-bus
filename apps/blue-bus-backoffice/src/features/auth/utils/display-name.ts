/** First word of a full name, for the greeting ("วิภา ผู้ดูแล" → "วิภา"). */
export function firstName(name: string): string {
  return name.trim().split(/\s+/)[0] ?? "";
}
