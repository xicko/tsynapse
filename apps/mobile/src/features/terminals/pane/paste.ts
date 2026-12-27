import { plural, t } from '@lingui/core/macro';
import { confirm, showToast } from '@tsynapse/ui';

import { fold, revealHidden } from '@/features/agents/text/plain-text';

import { withoutControls } from '../emulator/inserted-text';

const largestPaste = 512 * 1024;
const preview = { lines: 4, characters: 300 };

function cleanPaste(text: string): string {
  return withoutControls(text.replace(/\r\n?/g, '\n'));
}

function titleOf(text: string): string {
  const lines = text.replace(/\n$/, '').split('\n').length;
  return plural(lines, { one: 'Paste a line and Enter?', other: 'Paste # lines?' });
}

function askFirst(text: string): Promise<boolean> {
  const { shown, hiddenCharacters } = fold(text.trimEnd(), preview);
  const rest = hiddenCharacters > 0 ? '…' : '';
  return confirm({
    title: titleOf(text),
    message: `${t`Each line may run as soon as it is pasted.`}\n\n${revealHidden(shown)}${rest}`,
    confirmLabel: t`Paste`,
    icon: 'paste',
    because: 'outside',
  });
}

export async function approvePaste(text: string): Promise<string | undefined> {
  const cleaned = cleanPaste(text);
  if (cleaned.length > largestPaste) {
    showToast({
      title: t`Too much to paste`,
      message: t`Send it to the computer as a file instead.`,
      tone: 'error',
    });
    return undefined;
  }
  if (cleaned.includes('\n') && !(await askFirst(cleaned))) return undefined;
  return cleaned === '' ? undefined : cleaned;
}
