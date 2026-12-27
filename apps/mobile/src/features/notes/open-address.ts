import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { Linking } from 'react-native';

export async function openAddress(link: string): Promise<void> {
  try {
    await Linking.openURL(link);
  } catch {
    showToast({
      title: t`Could not open the link`,
      message: t`This device has no app for it.`,
      tone: 'error',
    });
  }
}
