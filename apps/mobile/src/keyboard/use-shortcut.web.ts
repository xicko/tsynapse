import { useEffect, useEffectEvent } from 'react';

import type { SizeStep } from '@/desktop/size';

import { isCovered, isTyping } from './free-keys';
import { onApple } from './on-apple';
import type { ArrowKey, ShortcutOptions } from './use-shortcut';

const codes: Readonly<Record<string, string>> = { ',': 'Comma' };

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

const arrows: Readonly<Record<string, ArrowKey>> = {
  ArrowLeft: 'left',
  ArrowRight: 'right',
  ArrowUp: 'up',
  ArrowDown: 'down',
};

export function useArrowShortcut(run: (arrow: ArrowKey) => void, enabled: boolean): void {
  const go = useEffectEvent(run);
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const { key, altKey, ctrlKey, metaKey, shiftKey } = event;
      const arrow = arrows[key];
      if (!arrow || !altKey || ctrlKey || shiftKey || metaKey !== onApple()) return;
      event.preventDefault();
      event.stopPropagation();
      go(arrow);
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [enabled]);
}

const brackets: Readonly<Record<string, 1 | -1>> = { BracketLeft: -1, BracketRight: 1 };

function tabStep({ key, code, ctrlKey, metaKey, shiftKey }: KeyboardEvent): 1 | -1 | undefined {
  if (ctrlKey && !metaKey && key === 'Tab') return shiftKey ? -1 : 1;
  return onApple() && metaKey && shiftKey && !ctrlKey ? brackets[code] : undefined;
}

export function useTabKeys(go: (step: 1 | -1) => void, enabled: boolean): void {
  const run = useEffectEvent(go);
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const step = event.altKey ? undefined : tabStep(event);
      if (!step || isCovered()) return;
      event.preventDefault();
      event.stopPropagation();
      run(step);
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [enabled]);
}

const sizeKeys: Readonly<Record<string, SizeStep>> = {
  '+': 'bigger',
  '=': 'bigger',
  '-': 'smaller',
  '0': 'usual size',
};

export function useSizeKeys(run: (step: SizeStep) => void, enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const { key, altKey, ctrlKey, metaKey } = event;
      const step = sizeKeys[key];
      if (!step || altKey || metaKey !== onApple() || ctrlKey === onApple()) return;
      event.preventDefault();
      event.stopPropagation();
      run(step);
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [run, enabled]);
}

export function usePlainKey(key: string, run: () => void, enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const { metaKey, ctrlKey, altKey, repeat, target } = event;
      if (event.key !== key || metaKey || ctrlKey || altKey || repeat) return;
      if (event.defaultPrevented || isTyping(target) || isCovered()) return;
      event.preventDefault();
      run();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [key, run, enabled]);
}
