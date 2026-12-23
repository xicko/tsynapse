const escape = '\x1b';
const erase = '\x7f';

export type SpecialKey =
  'escape' | 'tab' | 'up' | 'down' | 'left' | 'right' | 'home' | 'end' | 'pageUp' | 'pageDown';

export type Modifiers = { readonly ctrl: boolean; readonly alt: boolean };
export type KeyModifiers = Modifiers & { readonly shift: boolean };

const cursorKeys: Readonly<Partial<Record<SpecialKey, string>>> = {
  up: 'A',
  down: 'B',
  right: 'C',
  left: 'D',
  home: 'H',
  end: 'F',
};

const controlCodes: Readonly<Record<string, string>> = {
  ' ': '\x00',
  '2': '\x00',
  '3': '\x1b',
  '4': '\x1c',
  '5': '\x1d',
  '6': '\x1e',
  '7': '\x1f',
  '8': '\x7f',
  '-': '\x1f',
  '/': '\x1f',
  '?': '\x7f',
  [erase]: '\x08',
};

export function keySequence(
  key: SpecialKey,
  { ctrl, alt, shift }: KeyModifiers,
  applicationCursor: boolean,
): string {
  if (key === 'escape') return alt ? escape + escape : escape;
  if (key === 'tab') {
    if (shift) return `${escape}[Z`;
    return alt ? `${escape}\t` : '\t';
  }
  const held = 1 + (shift ? 1 : 0) + (alt ? 2 : 0) + (ctrl ? 4 : 0);
  const letter = cursorKeys[key];
  if (letter === undefined) {
    const code = key === 'pageUp' ? 5 : 6;
    return held > 1 ? `${escape}[${code};${held}~` : `${escape}[${code}~`;
  }
  if (held > 1) return `${escape}[1;${held}${letter}`;
  return `${escape}${applicationCursor ? 'O' : '['}${letter}`;
}

function withControl(character: string): string {
  const code = character.toUpperCase().charCodeAt(0);
  if (code >= 0x40 && code <= 0x5f) return String.fromCharCode(code & 0x1f);
  return controlCodes[character] ?? character;
}

export function isOneCharacter(text: string): boolean {
  return text !== '' && String.fromCodePoint(text.codePointAt(0) ?? 0) === text;
}

export function withModifiers(text: string, { ctrl, alt }: Modifiers): string {
  if (!isOneCharacter(text)) return text;
  const typed = ctrl ? withControl(text) : text;
  return alt ? escape + typed : typed;
}
