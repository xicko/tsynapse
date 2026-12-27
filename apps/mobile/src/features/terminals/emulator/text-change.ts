import { withoutControls } from './inserted-text';

export const guardCharacter = '\u00a0';

type FieldText = { readonly value: string; readonly caret: number };
export type TextChange = { readonly removed: number; readonly inserted: string };

const isHighSurrogate = (code: number) => code >= 0xd800 && code <= 0xdbff;

export function guardLength(value: string): number {
  let length = 0;
  while (value[length] === guardCharacter) length += 1;
  return length;
}

function commonStart(before: string, after: string): number {
  const longest = Math.min(before.length, after.length);
  let length = 0;
  while (length < longest && before[length] === after[length]) length += 1;
  return length > 0 && isHighSurrogate(before.charCodeAt(length - 1)) ? length - 1 : length;
}

export function textChange(before: string, after: FieldText): TextChange {
  const behindCaret = after.value.length - after.caret;
  const old = before.slice(0, Math.max(0, before.length - behindCaret));
  const next = after.value.slice(0, after.caret);
  const kept = commonStart(old, next);
  const typed = old.slice(Math.max(kept, guardLength(before)));
  const touchesGuard = kept < Math.min(old.length, guardLength(before));
  return {
    removed: typed === '' ? Number(touchesGuard) : Array.from(withoutControls(typed)).length,
    inserted: withoutControls(next.slice(kept)),
  };
}
