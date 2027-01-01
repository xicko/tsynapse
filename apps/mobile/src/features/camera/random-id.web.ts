const bytes = 16;

export function randomId(): string {
  const random = crypto.getRandomValues(new Uint8Array(bytes));
  random.set([((random[6] ?? 0) & 0x0f) | 0x40], 6);
  random.set([((random[8] ?? 0) & 0x3f) | 0x80], 8);
  const letters = Array.from(random, (byte) => byte.toString(16).padStart(2, '0')).join('');
  return letters.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/, '$1-$2-$3-$4-$5');
}
