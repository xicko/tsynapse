import type { Clip } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { putInClipboard } from '@/components/copy-text';

function sayCopied(copied: boolean): void {
  if (copied) showToast({ title: 'Copied. You can paste it here now' });
  else showToast({ title: 'Could not copy', tone: 'error' });
}

export const copyPin = async (text: string) => sayCopied(await putInClipboard(text));

export const copyClip = async ({ text, sensitive, expiresAt }: Clip) =>
  sayCopied(await putInClipboard(text, { isSecret: sensitive, until: expiresAt }));
