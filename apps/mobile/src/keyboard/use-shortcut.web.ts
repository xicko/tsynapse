import { useEffect, useEffectEvent } from 'react';

import type { SizeStep } from '@/desktop/size';

import { isCovered, isTyping } from './free-keys';
import { onApple } from './on-apple';
import type { ArrowKey, ShortcutOptions } from './use-shortcut';
import { isKey, isKeyAlone, isOnDigit, isOtherScript } from './which-key';

const inTerminal = (target: EventTarget | null) =>
  target instanceof Element && target.closest('.xterm') !== null;

function isHeld(event: KeyboardEvent, letter: string | undefined): boolean {
  if (letter === undefined || (/\W/.test(letter) && isOnDigit(event))) return false;
  return isKey(event, letter);
}

const isAtRest = ({ target }: KeyboardEvent) => isTyping(target) || isCovered();

function isShortcut(event: KeyboardEvent, letter: string, letterInTerminal?: string): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey, target } = event;
  if (altKey) return false;
  if (onApple()) return metaKey && !ctrlKey && !shiftKey && isHeld(event, letter);
  if (!ctrlKey || metaKey) return false;
  return inTerminal(target)
    ? shiftKey && isHeld(event, letterInTerminal)
    : !shiftKey && isHeld(event, letter);
}

export function shortcutLabel(letter: string): string | undefined {
  return onApple() ? `⌘${letter.toUpperCase()}` : `Ctrl+${letter.toUpperCase()}`;
}

export function useShortcut(
  letter: string,
  run: () => void,
  { enabled = true, inTerminal: letterInTerminal, whileTyping = true }: ShortcutOptions = {},
): void {
  useEffect(() => {
    if (!enabled) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isShortcut(event, letter, letterInTerminal)) return;
      if (!whileTyping && isAtRest(event)) return;
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) run();
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [letter, run, enabled, letterInTerminal, whileTyping]);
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

const sizePlaces: Readonly<Record<string, SizeStep>> = { Equal: 'bigger', Minus: 'smaller' };

function sizeStep(event: KeyboardEvent): SizeStep | undefined {
  const isShifted = event.shiftKey;
  if (!isShifted && isOnDigit(event)) return undefined;
  if (!isShifted && event.code === 'Digit0') return 'usual size';
  return sizeKeys[event.key] ?? (isOtherScript(event) ? sizePlaces[event.code] : undefined);
}

export function useSizeKeys(run: (step: SizeStep) => void, enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const { altKey, ctrlKey, metaKey } = event;
      const step = sizeStep(event);
      if (!step || altKey || metaKey !== onApple() || ctrlKey === onApple()) return;
      event.preventDefault();
      event.stopPropagation();
      run(step);
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [run, enabled]);
}

function isFree(event: KeyboardEvent): boolean {
  const { metaKey, ctrlKey, altKey, repeat, isComposing, defaultPrevented } = event;
  if (metaKey || ctrlKey || altKey || repeat || isComposing || defaultPrevented) return false;
  return !isAtRest(event);
}

export function usePlainKey(key: string, run: () => void, enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isFree(event) || !isKeyAlone(event, key)) return;
      event.preventDefault();
      run();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [key, run, enabled]);
}

const longestPause = 1_500;

export function useKeyAfter(
  first: string,
  runs: Readonly<Record<string, () => void>>,
  enabled: boolean,
): void {
  const follow = useEffectEvent((event: KeyboardEvent) => {
    const wanted = Object.keys(runs).find((key) => isKeyAlone(event, key));
    if (wanted !== undefined) runs[wanted]?.();
  });
  useEffect(() => {
    if (!enabled) return undefined;
    let begun = -Infinity;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Shift' || event.repeat) return;
      const follows = Date.now() - begun < longestPause;
      begun = -Infinity;
      if (!isFree(event) || event.key.length !== 1) return;
      if (follows) follow(event);
      else if (isKeyAlone(event, first)) begun = Date.now();
      else return;
      event.preventDefault();
      event.stopPropagation();
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [first, enabled]);
}

function historyStep(event: KeyboardEvent): 1 | -1 | undefined {
  const { key, altKey, ctrlKey, metaKey, shiftKey } = event;
  if (ctrlKey || shiftKey) return undefined;
  if (onApple()) return metaKey && !altKey && isHeld(event, ']') ? 1 : undefined;
  if (!altKey || metaKey) return undefined;
  if (key === 'ArrowLeft') return -1;
  return key === 'ArrowRight' ? 1 : undefined;
}

export function useHistoryKeys(enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    const onKeyDown = (event: KeyboardEvent) => {
      const step = historyStep(event);
      if (!step || event.defaultPrevented || isAtRest(event)) return;
      event.preventDefault();
      if (!event.repeat) window.history.go(step);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [enabled]);
}
