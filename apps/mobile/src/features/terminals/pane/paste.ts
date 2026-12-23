import { confirm, showToast } from '@tsynapse/ui';

import { fold, revealHidden } from '@/features/agents/text/plain-text';

const largestPaste = 512 * 1024;
const preview = { lines: 4, characters: 300 };
const controlCharacters = /[\x00-\x08\x0b-\x1f\x7f-\x9f]/g;

export function cleanPaste(text: string): string {
  return text.replace(/\r\n?/g, '\n').replace(controlCharacters, '');
}

function titleOf(text: string): string {
  const lines = text.replace(/\n$/, '').split('\n').length;
  return lines === 1 ? 'Paste a line and Enter?' : `Paste ${lines} lines?`;
}

function askFirst(text: string): Promise<boolean> {
  const { shown, hiddenCharacters } = fold(text.trimEnd(), preview);
  const rest = hiddenCharacters > 0 ? '…' : '';
  return confirm({
    title: titleOf(text),
    message: `Each line may run as soon as it is pasted.\n\n${revealHidden(shown)}${rest}`,
    confirmLabel: 'Paste',
  });
}

export async function approvePaste(text: string): Promise<string | undefined> {
  const cleaned = cleanPaste(text);
  if (cleaned.length > largestPaste) {
    showToast({
      title: 'Too much to paste',
      message: 'Send it to the computer as a file instead.',
      tone: 'error',
    });
    return undefined;
  }
  if (cleaned.includes('\n') && !(await askFirst(cleaned))) return undefined;
  return cleaned === '' ? undefined : cleaned;
}
