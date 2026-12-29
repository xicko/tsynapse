import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { putText, type Secrecy } from './put-text';

export async function putInClipboard(text: string, secrecy: Secrecy = {}): Promise<boolean> {
  try {
    return await putText(text, secrecy);
  } catch {
    return false;
  }
}

export async function copyText(text: string, what: string, secrecy?: Secrecy): Promise<void> {
  if (await putInClipboard(text, secrecy)) showToast({ title: t`${what} copied` });
  else showToast({ title: t`Could not copy`, tone: 'error' });
}
