const codes: Readonly<Record<string, string>> = {
  arb: 'ar',
  ben: 'bn',
  bul: 'bg',
  cat: 'ca',
  ces: 'cs',
  cmn: 'zh',
  dan: 'da',
  deu: 'de',
  ell: 'el',
  eng: 'en',
  est: 'et',
  fin: 'fi',
  fra: 'fr',
  heb: 'he',
  hin: 'hi',
  hrv: 'hr',
  hun: 'hu',
  ind: 'id',
  isl: 'is',
  ita: 'it',
  jpn: 'ja',
  kaz: 'kk',
  khk: 'mn',
  kir: 'ky',
  kor: 'ko',
  lav: 'lv',
  lit: 'lt',
  nld: 'nl',
  nob: 'nb',
  pes: 'fa',
  pol: 'pl',
  por: 'pt',
  ron: 'ro',
  rus: 'ru',
  slk: 'sk',
  spa: 'es',
  srp: 'sr',
  swe: 'sv',
  tha: 'th',
  tur: 'tr',
  ukr: 'uk',
  uzn: 'uz',
  vie: 'vi',
};

const asLikely = 0.9;
const enoughOfAnother = 0.2;
const latinWords = /[A-Za-z\u00C0-\u024F]+/g;

const lettersOf = (text: string) => text.match(/\p{L}/gu)?.length ?? 0;

function withoutForeignWords(text: string): string {
  const other = text.replace(latinWords, ' ');
  return lettersOf(other) > lettersOf(text) * enoughOfAnother ? other : text;
}

export async function languageOfText(
  text: string,
  expected: readonly string[],
): Promise<string | undefined> {
  const { francAll } = await import('franc');
  const own = withoutForeignWords(text);
  const found = francAll(own, { only: Object.keys(codes) }).map(
    ([code, likely]) => [codes[code], likely] as const,
  );
  const close = new Set(found.flatMap(([code, likely]) => (likely >= asLikely ? [code] : [])));
  const best = expected.find((code) => close.has(code)) ?? found[0]?.[0];
  if (best !== undefined) return best;
  return lettersOf(own.replace(latinWords, '')) === 0 ? 'en' : undefined;
}
