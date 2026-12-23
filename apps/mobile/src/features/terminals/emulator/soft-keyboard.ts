import type { Terminal } from '@xterm/xterm';

import { createStrictField } from './strict-field';
import { guardCharacter, guardLength, textChange } from './text-change';

const erase = '\x7f';
const guard = guardCharacter.repeat(16);
const leastGuard = 8;
const longestText = 256;
const namesOfText = ['Dead', 'Process', 'Unidentified'];

type SoftKeyboardEvents = {
  readonly onType: (text: string) => void;
  readonly onInsert: (text: string) => void;
};

function writesText({ isComposing, key, ctrlKey, altKey, metaKey }: KeyboardEvent) {
  if (isComposing || namesOfText.includes(key)) return true;
  return key.length === 1 && !ctrlKey && !altKey && !metaKey;
}

export function attachSoftKeyboard(
  terminal: Terminal,
  { onType, onInsert }: SoftKeyboardEvents,
): HTMLInputElement | undefined {
  const { element, textarea } = terminal;
  if (!element || !textarea) return undefined;
  const field = createStrictField();
  let composing = false;
  let before = guard;
  let keysSent = 0;

  function refill() {
    if (composing) return;
    field.value = guard;
    before = guard;
    field.setSelectionRange(guard.length, guard.length);
  }

  function refillWhenNeeded() {
    if (guardLength(field.value) < leastGuard || field.value.length > longestText) refill();
  }

  function onKeyDown(event: KeyboardEvent) {
    if (writesText(event)) return;
    const copy = new KeyboardEvent(event.type, event);
    const sentBefore = keysSent;
    event.stopPropagation();
    textarea?.dispatchEvent(copy);
    if (keysSent > sentBefore || copy.defaultPrevented) event.preventDefault();
    if (event.key === 'Enter') refill();
  }

  function onBeforeInput(event: InputEvent) {
    before = field.value;
    const breaksLine = ['insertLineBreak', 'insertParagraph'].includes(event.inputType);
    const lines = event.data ?? '';
    if (!breaksLine && !/[\r\n]/.test(lines)) return;
    event.preventDefault();
    if (breaksLine || /^(\r\n?|\n)$/.test(lines)) onType('\r');
    else onInsert(lines);
    refill();
  }

  function onInput() {
    const { value, selectionEnd } = field;
    const { removed, inserted } = textChange(before, {
      value,
      caret: selectionEnd ?? value.length,
    });
    before = value;
    if (removed > 0) onType(erase.repeat(removed));
    if (inserted !== '') onType(inserted);
    refillWhenNeeded();
  }

  function onCompositionEnd() {
    composing = false;
    setTimeout(refillWhenNeeded, 0);
  }

  textarea.tabIndex = -1;
  textarea.setAttribute('aria-hidden', 'true');
  textarea.style.pointerEvents = 'none';
  textarea.focus = (options) => field.focus(options);
  textarea.blur = () => field.blur();
  terminal.onKey(() => (keysSent += 1));

  field.addEventListener('keydown', onKeyDown);
  field.addEventListener('beforeinput', onBeforeInput);
  field.addEventListener('input', onInput);
  field.addEventListener('compositionstart', () => (composing = true));
  field.addEventListener('compositionend', onCompositionEnd);
  field.addEventListener('focus', () => {
    refill();
    textarea.dispatchEvent(new FocusEvent('focus'));
  });
  field.addEventListener('blur', () => {
    composing = false;
    textarea.dispatchEvent(new FocusEvent('blur'));
  });

  refill();
  element.append(field);
  return field;
}
