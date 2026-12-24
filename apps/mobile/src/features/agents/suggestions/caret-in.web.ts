import type { ChangeEvent } from './caret-in';

export function caretIn({ target }: ChangeEvent): number | undefined {
  return target instanceof HTMLTextAreaElement ? target.selectionEnd : undefined;
}
