const reach = 60;
const signs =
  /\b(?:code|otp|pin|passcode|verification|verify|2fa|tan)\b|(?:код|нууц үг|баталгаажуулах)/giu;
const numbers =
  /(?:\d{3}[ -]\d{3}|\d{4,8})(?![\d%:/]|[.,-]\d| \d|\s?(?:[$€£¥₮]|(?:usd|eur|mnt|төг|kb|mb|gb|min|hours?)\b))/giu;
const insideWord = /\p{L}$/u;
const insideNumber = /(?:\d[ -]?|[+$€£¥₮#.,:/])$/;
const year = /^(?:19|20)\d\d$/;

type Place = { readonly start: number; readonly end: number };

function placeOf(match: RegExpExecArray): Place {
  return { start: match.index, end: match.index + match[0].length };
}

function findAll(text: string, wanted: RegExp, unlessAfter: RegExp): readonly RegExpExecArray[] {
  return [...text.matchAll(wanted)].filter(
    ({ index }) => !unlessAfter.test(text.slice(Math.max(0, index - 2), index)),
  );
}

function distance(first: Place, second: Place): number {
  return Math.max(first.start - second.end, second.start - first.end);
}

export function oneTimeCodeOf(text: string): string | undefined {
  const near = findAll(text, signs, insideWord).map(placeOf);
  if (near.length === 0) return undefined;
  const [best] = findAll(text, numbers, insideNumber)
    .filter(([number]) => !year.test(number))
    .map((match) => ({
      code: match[0].replace(/\D/g, ''),
      away: Math.min(...near.map((sign) => distance(sign, placeOf(match)))),
    }))
    .filter(({ away }) => away <= reach)
    .sort((first, second) => first.away - second.away);
  return best?.code;
}

export function spacedCode(code: string): string {
  return code.length === 6 ? `${code.slice(0, 3)} ${code.slice(3)}` : code;
}
