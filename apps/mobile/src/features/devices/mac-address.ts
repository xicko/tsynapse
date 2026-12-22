const separators = /[\s:.-]/g;
const twelveDigits = /^[\da-f]{12}$/;

export function parseMacAddress(input: string): string | undefined {
  const digits = input.replace(separators, '').toLowerCase();
  if (!twelveDigits.test(digits)) return undefined;
  return digits.match(/../g)?.join(':');
}
