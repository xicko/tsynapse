import type { Clip } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { setStringAsync, type SetStringOptions } from 'expo-clipboard';

function optionsFor({ sensitive, expiresAt }: Clip): SetStringOptions {
  if (!sensitive) return {};
  return {
    android: { isSensitive: true },
    ios: { localOnly: true, expiresAt: new Date(expiresAt) },
  };
}

export async function copyClip(clip: Clip): Promise<void> {
  const copied = await setStringAsync(clip.text, optionsFor(clip)).catch(() => false);
  if (copied) showToast({ title: 'Copied. You can paste it here now' });
  else showToast({ title: 'Could not copy', tone: 'error' });
}
