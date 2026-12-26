import { onApple } from './on-apple';

type Pressed = Pick<KeyboardEvent, 'code' | 'altKey' | 'ctrlKey' | 'metaKey' | 'shiftKey'>;

const holding = /^(?:Alt|Control|Meta|Shift|OS)(?:Left|Right)?$|^(?:CapsLock|Fn)?$/;
const signs: Readonly<Record<string, string>> = { Ctrl: '⌃', Alt: '⌥', Shift: '⇧', Cmd: '⌘' };

export function globalKeysOf(event: Pressed): string | undefined {
  const { code, altKey, ctrlKey, metaKey, shiftKey } = event;
  if (holding.test(code) || !(altKey || ctrlKey || metaKey)) return undefined;
  const held = [ctrlKey && 'Ctrl', altKey && 'Alt', shiftKey && 'Shift', metaKey && 'Cmd'];
  return [...held.filter(Boolean), code.replace(/^(?:Key|Digit)/, '')].join('+');
}

export function globalKeysLabel(keys: string): string {
  const parts = keys.split('+');
  if (!onApple()) return parts.map((part) => (part === 'Cmd' ? 'Win' : part)).join('+');
  const held = Object.keys(signs).filter((name) => parts.includes(name));
  return [...held.map((name) => signs[name]), parts.at(-1)].join('');
}
