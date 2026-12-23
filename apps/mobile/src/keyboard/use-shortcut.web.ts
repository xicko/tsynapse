import { useEffect } from 'react';

import { isCovered, isTyping } from './free-keys';
import type { ShortcutOptions } from './use-shortcut';

const codes: Readonly<Record<string, string>> = { ',': 'Comma' };

const onApple = () => /mac|iphone|ipad/i.test(navigator.userAgent);

const inTerminal = (target: EventTarget | null) =>
  target instanceof Element && target.closest('.xterm') !== null;

function codeOf(letter: string): string {
  return codes[letter] ?? (/\d/.test(letter) ? `Digit${letter}` : `Key${letter.toUpperCase()}`);
}

function isKey({ key, code }: KeyboardEvent, letter: string | undefined): boolean {
  if (letter === undefined) return false;
  const written = key.toLowerCase();
  return written === letter || (!/^[a-z0-9]$/.test(written) && code === codeOf(letter));
}

function isShortcut(event: KeyboardEvent, letter: string, letterInTerminal?: string): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey, target } = event;
  if (altKey) return false;
  if (onApple()) return metaKey && !ctrlKey && !shiftKey && isKey(event, letter);
  if (!ctrlKey || metaKey) return false;
  return inTerminal(target)
    ? shiftKey && isKey(event, letterInTerminal)
    : !shiftKey && isKey(event, letter);
}

export function shortcutLabel(letter: string): string | undefined {
  return onApple() ? `⌘${letter.toUpperCase()}` : `Ctrl+${letter.toUpperCase()}`;
}

export function useShortcut(
  letter: string,
  run: () => void,
  { enabled = true, inTerminal: letterInTerminal }: ShortcutOptions = {},
): void {
  useEffect(() => {
    if (!enabled) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isShortcut(event, letter, letterInTerminal)) return;
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) run();
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [letter, run, enabled, letterInTerminal]);
}

export function usePlainKey(key: string, run: () => void): void {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const { metaKey, ctrlKey, altKey, repeat, target } = event;
      if (event.key !== key || metaKey || ctrlKey || altKey || repeat) return;
      if (event.defaultPrevented || isTyping(target) || isCovered()) return;
      event.preventDefault();
      run();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [key, run]);
}
