import { openWhenAgreed } from '@/components/open-link';

import { linkTarget } from '../emulator/link-target';

export async function askToOpen(text: string): Promise<void> {
  const target = linkTarget(text);
  if (target === undefined) return;
  const host = revealHidden(new URL(target).host);
  const agreed = await confirm({
    title: t`Open this link?`,
    message: `${t`It opens ${host}.`}\n\n${revealHidden(target)}`,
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
