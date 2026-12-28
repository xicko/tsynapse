import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { confirm, showToast } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { copyText } from './copy-text';
import { revealHidden } from './plain-text';

const onlyPlainLetters = /^[!-~]*$/;

function whereItLeads(host: string | undefined): string {
  if (host === undefined) return t`It opens a new mail.`;
  const looksLikeAnother = !onlyPlainLetters.test(host) || /(?:^|\.)xn--/i.test(host);
  const shown = revealHidden(host);
  return [
    t`It opens ${shown}.`,
    looksLikeAnother && t`Some of its letters can look like those of another address.`,
  ]
    .filter(Boolean)
    .join(' ');
}

export function agreesToOpen(target: string, host: string | undefined): Promise<boolean> {
  return confirm({
    title: t`Open this link?`,
    message: `${whereItLeads(host)}\n\n${revealHidden(target)}`,
    confirmLabel: t`Open`,
    icon: 'open',
    because: 'outside',
    instead: {
      label: t`Copy the link`,
      icon: Copy,
      onPress: () => void copyText(target, t`Link`),
    },
  });
}

export async function openWhenAgreed(target: string, host: string | undefined): Promise<void> {
  if (!(await agreesToOpen(target, host))) return;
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
