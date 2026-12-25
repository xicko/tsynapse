export const longestTarget = 600;

const web = /^https?:\/\//i;
const mail = 'mailto:';
const places = ['https://', 'http://', mail] as const;
const devicePage = 'tsynapse://devices/';
const deviceName = /^[\w.-]{1,64}$/;
const forbidden = /[\s<>"\\\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u;
const strangeInAHost = /[@%]/;
const punctuation = '.,;:!?\'"*_~';

export function hostOf(target: string): string | undefined {
  const scheme = web.exec(target);
  if (!scheme) return undefined;
  const rest = target.slice(scheme[0].length);
  const end = rest.search(/[/?#]/);
  return end === -1 ? rest : rest.slice(0, end);
}

export function isOpenable(target: string): boolean {
  if (target.length > longestTarget || forbidden.test(target)) return false;
  const host = hostOf(target);
  if (host !== undefined) return host !== '' && !strangeInAHost.test(host);
  return target.length > mail.length && target.slice(0, mail.length).toLowerCase() === mail;
}

export function deviceIn(target: string): string | undefined {
  const name = target.startsWith(devicePage) ? target.slice(devicePage.length) : '';
  return deviceName.test(name) ? name : undefined;
}

export function mayNameADevice(text: string): boolean {
  return text.includes(devicePage);
}

export function mayBecomeOpenable(start: string): boolean {
  const lower = start.toLowerCase();
  return places.some((place) => place.startsWith(lower) || lower.startsWith(place));
}

function countIn(text: string, character: string): number {
  return text.split(character).length - 1;
}

function withoutPunctuation(address: string): string {
  let end = address.length;
  let round = countIn(address, ')') - countIn(address, '(');
  let square = countIn(address, ']') - countIn(address, '[');
  for (; end > 0; end -= 1) {
    const last = address[end - 1] ?? '';
    if (last === ')' && round > 0) round -= 1;
    else if (last === ']' && square > 0) square -= 1;
    else if (!punctuation.includes(last)) break;
  }
  return address.slice(0, end);
}

export function bareTargetAt(text: string, from: number): string | undefined {
  const near = text.slice(from, from + longestTarget + 1);
  if (!web.test(near)) return undefined;
  const end = near.search(/[\s<>"`|]/);
  const target = withoutPunctuation(end === -1 ? near : near.slice(0, end));
  return isOpenable(target) ? target : undefined;
}
