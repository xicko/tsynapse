import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { getImageAsync, getStringAsync, hasImageAsync } from 'expo-clipboard';
import { Platform } from 'react-native';

import { putInClipboard } from '@/components/copy-text';
import { largestPicture } from '@/hub/picture-request';

type Found = { readonly text: string } | { readonly picture: string };

const charactersForThreeBytes = 4;
const longestAddress = (largestPicture / 3) * charactersForThreeBytes;
const addressOfPicture = /^content:\/\/\S+$/;

export function canReadClipboard(): boolean {
  return Platform.OS !== 'web' || 'clipboard' in navigator;
}

async function readPicture(): Promise<string | undefined> {
  if (!(await hasImageAsync())) return undefined;
  const exact = await getImageAsync({ format: 'png' });
  if (!exact || exact.data.length <= longestAddress) return exact?.data;
  return (await getImageAsync({ format: 'jpeg', jpegQuality: 0.8 }))?.data;
}

export const tellUnreadable = () =>
  showToast({
    title: t`Could not paste`,
    message: t`The clipboard cannot be read. Allow it for this app.`,
    tone: 'error',
  });

async function orSay<Value>(read: () => Promise<Value | undefined>): Promise<Value | undefined> {
  try {
    const found = await read();
    if (!found) showToast({ title: t`Nothing to paste`, message: t`The clipboard is empty.` });
    return found;
  } catch {
    tellUnreadable();
    return undefined;
  }
}

export const readClipboard = (): Promise<string | undefined> => orSay(() => getStringAsync());

export const readTextOrPicture = (): Promise<Found | undefined> =>
  orSay(async () => {
    const text = await getStringAsync();
    if (text !== '' && !addressOfPicture.test(text)) return { text };
    const picture = await readPicture();
    if (picture !== undefined) return { picture };
    return text === '' ? undefined : { text };
  });

export async function writeClipboard(text: string): Promise<void> {
  if (await putInClipboard(text)) showToast({ title: t`Copied` });
  else showToast({ title: t`Could not copy`, tone: 'error' });
}
