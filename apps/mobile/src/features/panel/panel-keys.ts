import { onApple } from '@/keyboard/on-apple';

type Pressed = Pick<
  KeyboardEvent,
  'key' | 'code' | 'altKey' | 'ctrlKey' | 'metaKey' | 'shiftKey' | 'isComposing'
>;

export type PanelKey =
  | { readonly kind: 'move'; readonly by: number }
  | { readonly kind: 'take'; readonly place?: number }
  | { readonly kind: 'pin' | 'delete' | 'leave' | 'stay' };

const steps: Readonly<Record<string, number>> = {
  ArrowDown: 1,
  ArrowUp: -1,
  PageDown: 7,
  PageUp: -7,
};

export function panelKeyOf(event: Pressed, typed: string): PanelKey | undefined {
  const { key, code, altKey, ctrlKey, metaKey, isComposing } = event;
  if (isComposing) return undefined;
  const by = steps[key];
  if (by !== undefined && !altKey && !ctrlKey && !metaKey) return { kind: 'move', by };
  if (key === 'Enter') return { kind: 'take' };
  if (key === 'Escape') return { kind: 'leave' };
  if (key === 'Tab') return { kind: 'stay' };
  const digit = /^Digit([1-9])$/.exec(code)?.[1];
  const commands = onApple() ? metaKey && !ctrlKey : ctrlKey && !metaKey;
  if (digit && commands) return { kind: 'take', place: Number(digit) - 1 };
  if (!altKey || ctrlKey || metaKey) return undefined;
  if (code === 'KeyP') return { kind: 'pin' };
  if (typed === '' && (key === 'Backspace' || key === 'Delete')) return { kind: 'delete' };
  return undefined;
}

export const numberLabel = (place: number) => (onApple() ? `⌘${place + 1}` : `Ctrl+${place + 1}`);

export const otherLabel = (key: string) => (onApple() ? `⌥${key}` : `Alt+${key}`);
