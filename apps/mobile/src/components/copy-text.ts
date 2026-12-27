import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { setStringAsync, type SetStringOptions } from 'expo-clipboard';

type Secrecy = { readonly isSecret?: boolean | undefined; readonly until?: string };

function hiddenOptions(until: string | undefined): SetStringOptions {
  const ending = until === undefined ? {} : { expiresAt: new Date(until) };
  return { android: { isSensitive: true }, ios: { localOnly: true, ...ending } };
}

export async function putInClipboard(
  text: string,
  { isSecret = false, until }: Secrecy = {},
): Promise<boolean> {
  try {
    return await (isSecret ? setStringAsync(text, hiddenOptions(until)) : setStringAsync(text));
  } catch {
    return false;
  }
}

export async function copyText(text: string, what: string, secrecy?: Secrecy): Promise<void> {
  if (await putInClipboard(text, secrecy)) showToast({ title: t`${what} copied` });
  else showToast({ title: t`Could not copy`, tone: 'error' });
}
