type Pressed = Pick<KeyboardEvent, 'key' | 'code' | 'shiftKey'>;

const places: Readonly<Record<string, string>> = {
  ',': 'Comma',
  '/': 'Slash',
  '?': 'Slash',
  ']': 'BracketRight',
};

const plain = /^[a-z0-9]$/;
const otherScript = /^(?!\p{Script=Latin})\p{L}$/u;

const placeOf = (letter: string) =>
  /\d/.test(letter) ? `Digit${letter}` : `Key${letter.toUpperCase()}`;

export const isOnDigit = ({ code }: Pick<Pressed, 'code'>) => /^Digit[1-9]$/.test(code);

export const isOtherScript = ({ key }: Pick<Pressed, 'key'>) => otherScript.test(key);

export function isKey(event: Pressed, wanted: string): boolean {
  const { code, shiftKey } = event;
  const written = event.key.toLowerCase();
  if (written === wanted) return true;
  const place = places[wanted];
  if (place === undefined) return !plain.test(written) && code === placeOf(wanted);
  return isOtherScript(event) && code === place && shiftKey === (wanted === '?');
}

export function isKeyAlone(event: Pressed, wanted: string): boolean {
  return isKey(event, wanted) && !(event.shiftKey && plain.test(wanted));
}
