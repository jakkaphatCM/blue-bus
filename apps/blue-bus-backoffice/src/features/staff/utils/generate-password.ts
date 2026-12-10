const UPPER = "ABCDEFGHJKLMNPQRSTUVWXYZ";
const LOWER = "abcdefghijkmnpqrstuvwxyz";
const DIGITS = "23456789";
const ALPHABET = UPPER + LOWER + DIGITS;
const GROUPS = 3;
const GROUP_LENGTH = 4;

function defaultRandom(n: number): Uint32Array {
  return crypto.getRandomValues(new Uint32Array(n));
}

/** A uniform integer in [0, max) by rejection sampling, so no value is favoured. */
function randomInt(max: number, random: (n: number) => Uint32Array): number {
  const limit = Math.floor(0x1_0000_0000 / max) * max;
  for (;;) {
    const v = random(1)[0] ?? limit;
    if (v < limit) return v % max;
  }
}

function pick(chars: string, random: (n: number) => Uint32Array): string {
  return chars.charAt(randomInt(chars.length, random));
}

/**
 * Three groups of four joined by "-": each group holds an upper-case letter,
 * a lower-case letter and a digit, plus one more from the whole alphabet.
 */
export function generateStaffPassword(random: (n: number) => Uint32Array = defaultRandom): string {
  const groups: string[] = [];
  for (let g = 0; g < GROUPS; g++) {
    const chars = [pick(UPPER, random), pick(LOWER, random), pick(DIGITS, random)];
    while (chars.length < GROUP_LENGTH) chars.push(pick(ALPHABET, random));
    for (let i = chars.length - 1; i > 0; i--) {
      const j = randomInt(i + 1, random);
      const a = chars[i] ?? "";
      chars[i] = chars[j] ?? "";
      chars[j] = a;
    }
    groups.push(chars.join(""));
  }
  return groups.join("-");
}
