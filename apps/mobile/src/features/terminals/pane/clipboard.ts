import { showToast } from '@tsynapse/ui';
import { getStringAsync, setStringAsync } from 'expo-clipboard';
import { Platform } from 'react-native';

export function canReadClipboard(): boolean {
  return Platform.OS !== 'web' || 'clipboard' in navigator;
}

export async function readClipboard(): Promise<string | undefined> {
  try {
    const text = await getStringAsync();
    if (text === '') showToast({ title: 'Nothing to paste', message: 'The clipboard is empty.' });
    return text;
  } catch {
    showToast({
      title: 'Could not paste',
      message: 'The clipboard cannot be read. Allow it for this app.',
      tone: 'error',
    });
    return undefined;
  }
}

export async function writeClipboard(text: string): Promise<void> {
  const copied = await setStringAsync(text).catch(() => false);
  if (copied) showToast({ title: 'Copied' });
  else showToast({ title: 'Could not copy', tone: 'error' });
}
