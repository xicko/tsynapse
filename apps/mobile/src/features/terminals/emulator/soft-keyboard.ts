import type { Terminal } from '@xterm/xterm';

import { createGuardedField, writesText } from './guarded-field';

const erase = '\x7f';

export function attachSoftKeyboard(
  terminal: Terminal,
  onType: (text: string) => void,
): HTMLInputElement | undefined {
  const { element, textarea } = terminal;
  if (!element || !textarea) return undefined;
  const { field, refill } = createGuardedField({
    onEnter: () => onType('\r'),
    onChange: ({ removed, inserted }) => {
      if (removed > 0) onType(erase.repeat(removed));
      if (inserted !== '') onType(inserted);
    },
  });
  let keysSent = 0;

  function onKeyDown(event: KeyboardEvent) {
    if (writesText(event)) return;
    const copy = new KeyboardEvent(event.type, event);
    const sentBefore = keysSent;
    event.stopPropagation();
    textarea?.dispatchEvent(copy);
    if (keysSent > sentBefore || copy.defaultPrevented) event.preventDefault();
    if (event.key === 'Enter') refill();
  }

  textarea.tabIndex = -1;
  textarea.setAttribute('aria-hidden', 'true');
  textarea.style.pointerEvents = 'none';
  textarea.focus = (options) => field.focus(options);
  textarea.blur = () => field.blur();
  terminal.onKey(() => (keysSent += 1));

  field.addEventListener('keydown', onKeyDown);
  field.addEventListener('focus', () => textarea.dispatchEvent(new FocusEvent('focus')));
  field.addEventListener('blur', () => textarea.dispatchEvent(new FocusEvent('blur')));

  element.append(field);
  return field;
}
