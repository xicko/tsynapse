import { guardLength, textChange } from './text-change';

const erase = '\x7f';
const guard = '\n'.repeat(16);
const leastGuard = 8;
const longestText = 256;
const unknownKey = 229;

type SoftKeyboardEvents = {
  readonly onType: (text: string) => void;
  readonly onInsert: (text: string) => void;
};

function writesText({ isComposing, keyCode, key, ctrlKey, altKey, metaKey }: KeyboardEvent) {
  if (isComposing || keyCode === unknownKey) return true;
  return key.length === 1 && !ctrlKey && !altKey && !metaKey;
}

export function attachSoftKeyboard(
  host: HTMLElement,
  field: HTMLTextAreaElement,
  { onType, onInsert }: SoftKeyboardEvents,
): () => void {
  const listening = new AbortController();
  const options = { capture: true, signal: listening.signal };
  let composing = false;
  let before = guard;

  function refill() {
    if (composing) return;
    field.value = guard;
    field.setSelectionRange(guard.length, guard.length);
  }

  function refillWhenNeeded() {
    if (guardLength(field.value) < leastGuard || field.value.length > longestText) refill();
  }

  const refillLater = () => setTimeout(refillWhenNeeded, 0);

  function onKeyDown(event: KeyboardEvent) {
    if (writesText(event)) event.stopPropagation();
    else refillLater();
  }

  function onInput(event: Event) {
    event.stopPropagation();
    const { removed, inserted } = textChange(before, {
      value: field.value,
      caret: field.selectionEnd,
    });
    before = field.value;
    if (removed > 0) onType(erase.repeat(removed));
    if (inserted === '\n') onType('\r');
    else if (inserted.includes('\n')) onInsert(inserted);
    else if (inserted !== '') onType(inserted);
    if (inserted.includes('\n')) refill();
    else refillWhenNeeded();
  }

  const compose = (active: boolean) => (event: Event) => {
    event.stopPropagation();
    composing = active;
    if (!active) refillLater();
  };

  host.addEventListener('keydown', onKeyDown, options);
  host.addEventListener('keypress', (event) => event.stopPropagation(), options);
  host.addEventListener('beforeinput', () => (before = field.value), options);
  host.addEventListener('input', onInput, options);
  host.addEventListener('compositionstart', compose(true), options);
  host.addEventListener('compositionupdate', (event) => event.stopPropagation(), options);
  host.addEventListener('compositionend', compose(false), options);
  host.addEventListener('focusin', refill, options);

  for (const name of ['autocomplete', 'autocorrect', 'autocapitalize']) {
    field.setAttribute(name, 'off');
  }
  field.spellcheck = false;
  field.style.fontSize = '16px';
  refill();
  return () => listening.abort();
}
