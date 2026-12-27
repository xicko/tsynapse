import { Copy } from '@tamagui/lucide-icons';
import { confirm, showToast } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { copyText } from '@/components/copy-text';
import { revealHidden } from '@/features/agents/text/plain-text';

import { linkTarget } from '../emulator/link-target';

export async function askToOpen(text: string): Promise<void> {
  const target = linkTarget(text);
  if (target === undefined) return;
  const agreed = await confirm({
    title: 'Open this link?',
    message: `It leads to ${revealHidden(new URL(target).host)}.\n\n${revealHidden(target)}`,
    confirmLabel: 'Open',
    icon: 'open',
    instead: {
      label: 'Copy the link',
      icon: Copy,
      onPress: () => void copyText(target, 'Link'),
    },
  });
  if (!agreed) return;
  try {
    await Linking.openURL(target);
  } catch {
    showToast({
      title: 'Could not open the link',
      message: 'This device has no app for it.',
      tone: 'error',
    });
  }
}
