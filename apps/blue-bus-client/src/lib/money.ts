// The API sends money as decimal strings ("550.00"). Arithmetic happens in
// integer satang so sums never pick up floating-point error.

export function toSatang(amount: string): number {
  const match = /^(-?)(\d+)(?:\.(\d{1,2}))?$/.exec(amount.trim());
  if (!match) throw new Error(`invalid money amount: ${amount}`);
  const [, sign = "", baht = "0", fraction = ""] = match;
  const satang = Number(baht) * 100 + Number(fraction.padEnd(2, "0"));
  return sign ? -satang : satang;
}

export function fromSatang(satang: number): string {
  const abs = Math.abs(satang);
  const text = `${String(Math.floor(abs / 100))}.${String(abs % 100).padStart(2, "0")}`;
  return satang < 0 ? `-${text}` : text;
}

export function multiplyMoney(amount: string, n: number): string {
  return fromSatang(toSatang(amount) * n);
}
