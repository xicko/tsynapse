import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { confirm, showToast } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { copyText } from '@/components/copy-text';
import { revealHidden } from '@/features/agents/text/plain-text';

import { linkTarget } from '../emulator/link-target';

export async function askToOpen(text: string): Promise<void> {
  const target = linkTarget(text);
  if (target === undefined) return;
  const host = revealHidden(new URL(target).host);
  const agreed = await confirm({
    title: t`Open this link?`,
    message: `${t`It leads to ${host}.`}\n\n${revealHidden(target)}`,
    confirmLabel: t`Open`,
    icon: 'open',
    because: 'outside',
    instead: {
      label: t`Copy the link`,
      icon: Copy,
      onPress: () => void copyText(target, t`Link`),
    },
  });
  if (!agreed) return;
  try {
    await Linking.openURL(target);
  } catch {
    showToast({
      title: t`Could not open the link`,
      message: t`This device has no app for it.`,
      tone: 'error',
    });
  }
}
