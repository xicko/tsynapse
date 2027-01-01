import { isCovered, isTyping } from '@/keyboard/free-keys';

function holdsText({ activeElement }: Document): boolean {
  if (!isTyping(activeElement)) return false;
  const isField =
    activeElement instanceof HTMLInputElement || activeElement instanceof HTMLTextAreaElement;
  if (!isField || activeElement.closest('.xterm')) return true;
  return activeElement.value.trim() !== '';
}

export const isPageFree = (): boolean => !isCovered() && !holdsText(document);
