import type { Bytes } from '@/features/terminals/connection/bytes';
import { createGuardedField, writesText } from '@/features/terminals/emulator/guarded-field';

import { key, metaKeys, press, type, type KeyName } from '../messages';

const pasteGap = 250;
const firstPasteGap = 500;
const restTime = 5_000;
const pasteKind = 9;

const named: Readonly<Record<string, KeyName>> = {
  Enter: 'enter',
  Tab: 'tab',
  Escape: 'back',
  ArrowUp: 'up',
  ArrowDown: 'down',
  ArrowLeft: 'left',
  ArrowRight: 'right',
  Home: 'moveHome',
  End: 'moveEnd',
  PageUp: 'pageUp',
  PageDown: 'pageDown',
  Delete: 'deleteForward',
};

function metaOf({ shiftKey, altKey }: KeyboardEvent): number {
  return (shiftKey ? metaKeys.shift : 0) | (altKey ? metaKeys.alt : 0);
}

type Waiting = string | Bytes;

const isPaste = ([kind]: Bytes) => kind === pasteKind;

function createWriter(send: (message: Bytes) => void) {
  let waiting: Waiting[] = [];
  let timer: ReturnType<typeof setTimeout> | undefined;
  let pastedAt = -Infinity;

  function gapNow() {
    const isFirst = Date.now() - pastedAt > restTime;
    pastedAt = Date.now();
    return isFirst ? firstPasteGap : pasteGap;
  }

  function flush() {
    timer = undefined;
    while (timer === undefined) {
      const next = waiting.shift();
      if (next === undefined) return;
      const messages = typeof next === 'string' ? type(next) : [next];
      messages.forEach(send);
      if (messages.some(isPaste)) timer = setTimeout(flush, gapNow());
    }
  }

  function add(next: Waiting) {
    const last = waiting.at(-1);
    if (typeof next === 'string' && typeof last === 'string') {
      waiting = [...waiting.slice(0, -1), last + next];
    } else {
      waiting.push(next);
    }
    if (timer === undefined) flush();
  }

  return { add, stop: () => clearTimeout(timer) };
}

export function followTyping(host: HTMLElement, label: string, send: (message: Bytes) => void) {
  const writer = createWriter(send);
  const { field, refill } = createGuardedField({
    onEnter: () => press('enter').forEach(writer.add),
    onChange: ({ removed, inserted }) => {
      for (let count = 0; count < removed; count += 1) press('erase').forEach(writer.add);
      if (inserted !== '') writer.add(inserted);
    },
  });
  const pressed = new Map<string, KeyName>();
  field.setAttribute('aria-label', label);

  function onKeyDown(event: KeyboardEvent) {
    const isShortcut = event.ctrlKey || event.metaKey;
    if (isShortcut && event.key.toLowerCase() === 'a') {
      event.preventDefault();
      press('a', metaKeys.control).forEach(writer.add);
      return;
    }
    const name = named[event.key];
    if (isShortcut || writesText(event) || !name) return;
    event.preventDefault();
    pressed.set(event.key, name);
    writer.add(key(name, 'down', metaOf(event), event.repeat ? 1 : 0));
    refill();
  }

  function onKeyUp(event: KeyboardEvent) {
    const name = pressed.get(event.key);
    if (!name) return;
    pressed.delete(event.key);
    writer.add(key(name, 'up', metaOf(event)));
  }

  function onPaste(event: ClipboardEvent) {
    event.preventDefault();
    const text = event.clipboardData?.getData('text/plain') ?? '';
    if (text !== '') writer.add(text);
  }

  function letGo() {
    for (const name of pressed.values()) writer.add(key(name, 'up'));
    pressed.clear();
  }

  field.addEventListener('keydown', onKeyDown);
  field.addEventListener('keyup', onKeyUp);
  field.addEventListener('paste', onPaste);
  field.addEventListener('blur', letGo);
  host.append(field);

  return {
    field,
    stop: () => {
      letGo();
      writer.stop();
      field.remove();
    },
  };
}
