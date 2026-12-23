import { showToast } from '@tsynapse/ui';
import { setStringAsync } from 'expo-clipboard';

export async function copyText(text: string, what: string): Promise<void> {
  const copied = await setStringAsync(text).catch(() => false);
  if (copied) showToast({ title: `${what} copied` });
  else showToast({ title: 'Could not copy', tone: 'error' });
}
