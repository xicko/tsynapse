import { openWhenAgreed } from '@/components/open-link';

import { hostOf, isOpenable } from '../markdown/link-targets';

const onlyPlainLetters = /^[!-~]*$/;

function whereItLeads(target: string): string {
  const host = hostOf(target);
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

export function agreesToOpen(target: string): Promise<boolean> {
  return confirm({
    title: t`Open this link?`,
    message: `${whereItLeads(target)}\n\n${revealHidden(target)}`,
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

export async function askToOpen(target: string): Promise<void> {
  if (isOpenable(target)) await openWhenAgreed(target, hostOf(target));
}
