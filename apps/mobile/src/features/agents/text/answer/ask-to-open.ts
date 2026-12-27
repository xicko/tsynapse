import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { confirm, showToast } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { copyText } from '@/components/copy-text';

import { hostOf, isOpenable } from '../markdown/link-targets';
import { revealHidden } from '../plain-text';

const onlyPlainLetters = /^[!-~]*$/;

function whereItLeads(target: string): string {
  const host = hostOf(target);
  if (host === undefined) return t`It writes a mail.`;
  const looksLikeAnother = !onlyPlainLetters.test(host) || /(?:^|\.)xn--/i.test(host);
  const shown = revealHidden(host);
  return [
    t`It leads to ${shown}.`,
    looksLikeAnother && t`Some of its letters can look like those of another address.`,
  ]
    .filter(Boolean)
    .join(' ');
}

export function agreesToOpen(target: string): Promise<boolean> {
  return confirm({
    title: 'Open this link?',
    message: `${whereItLeads(target)}\n\n${revealHidden(target)}`,
    confirmLabel: 'Open',
    icon: 'open',
    instead: {
      label: 'Copy the link',
      icon: Copy,
      onPress: () => void copyText(target, 'Link'),
    },
  });
}

export async function askToOpen(target: string): Promise<void> {
  if (!isOpenable(target) || !(await agreesToOpen(target))) return;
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
