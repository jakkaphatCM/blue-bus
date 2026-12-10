// Module-level memory only: a reload loses it on purpose. Never persist this.
const passwords = new Map<string, string>();

export function rememberOneTimePassword(staffId: string, password: string): void {
  passwords.set(staffId, password);
}

/** Returns the password once, then forgets it. */
export function takeOneTimePassword(staffId: string): string | null {
  const password = passwords.get(staffId) ?? null;
  passwords.delete(staffId);
  return password;
}
