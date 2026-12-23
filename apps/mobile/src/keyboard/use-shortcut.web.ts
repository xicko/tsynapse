import { useEffect } from 'react';

import type { ShortcutOptions } from './use-shortcut';

const onApple = () => /mac|iphone|ipad/i.test(navigator.userAgent);

const inTerminal = (target: EventTarget | null) =>
  target instanceof Element && target.closest('.xterm') !== null;

function isShortcut(event: KeyboardEvent, letter: string, letterInTerminal?: string): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey, target } = event;
  const key = event.key.toLowerCase();
  if (altKey) return false;
  if (onApple()) return metaKey && !ctrlKey && !shiftKey && key === letter;
  if (!ctrlKey || metaKey) return false;
  return inTerminal(target) ? shiftKey && key === letterInTerminal : !shiftKey && key === letter;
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
