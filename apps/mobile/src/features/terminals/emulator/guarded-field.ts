import { isEnter } from './inserted-text';
import { createStrictField } from './strict-field';
import { guardCharacter, guardLength, textChange, type TextChange } from './text-change';

const guard = guardCharacter.repeat(16);
const leastGuard = 8;
const longestText = 256;
const namesOfText = ['Dead', 'Process', 'Unidentified'];

export function writesText({ isComposing, key, ctrlKey, altKey, metaKey }: KeyboardEvent) {
  if (isComposing || namesOfText.includes(key)) return true;
  return key.length === 1 && !ctrlKey && !altKey && !metaKey;
}

type Typing = {
  readonly onEnter: () => void;
  readonly onChange: (change: TextChange) => void;
};

export function createGuardedField({ onEnter, onChange }: Typing) {
  const field = createStrictField();
  let isComposing = false;
  let before = guard;

  function refill() {
    if (isComposing) return;
    field.value = guard;
    before = guard;
    field.setSelectionRange(guard.length, guard.length);
  }

  function refillWhenNeeded() {
    if (guardLength(field.value) < leastGuard || field.value.length > longestText) refill();
  }

  function onBeforeInput(event: InputEvent) {
    before = field.value;
    const breaksLine = ['insertLineBreak', 'insertParagraph'].includes(event.inputType);
    if (!breaksLine && !isEnter(event.data ?? '')) return;
    event.preventDefault();
    onEnter();
    refill();
  }

  function onInput() {
    const { value, selectionEnd } = field;
    const change = textChange(before, { value, caret: selectionEnd ?? value.length });
    before = value;
    onChange(change);
    refillWhenNeeded();
  }

  function onCompositionEnd() {
    isComposing = false;
    setTimeout(refillWhenNeeded, 0);
  }

  field.addEventListener('beforeinput', onBeforeInput);
  field.addEventListener('input', onInput);
  field.addEventListener('compositionstart', () => (isComposing = true));
  field.addEventListener('compositionend', onCompositionEnd);
  field.addEventListener('focus', refill);
  field.addEventListener('blur', () => (isComposing = false));
  refill();

  return { field, refill };
}
