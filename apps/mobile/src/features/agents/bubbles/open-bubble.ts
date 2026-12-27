import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { MessageCircle } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';
import { tsynapseNative, type SessionBubbles } from 'tsynapse-native';

import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';

async function askForMessages(): Promise<void> {
  const agrees = await confirm({
    title: t`Notifications are off`,
    message: t`Allow notifications first. A bubble is one that floats.`,
    confirmLabel: t`Allow notifications`,
    icon: 'agree',
    because: 'outside',
  });
  if (agrees) await tsynapseNative.services?.allowNotifications();
}

async function askForBubbles(bubbles: SessionBubbles): Promise<void> {
  const agrees = await confirm({
    title: t`Bubbles are off for tsynapse`,
    message: t`Choose "All conversations can bubble" and come back.`,
    confirmLabel: t`Open the settings`,
    icon: 'open',
    because: 'outside',
  });
  if (!agrees || bubbles.openSettings()) return;
  showToast({
    title: t`Could not open the settings`,
    message: t`Look for Bubbles in the notification settings of Android.`,
    tone: 'error',
  });
}

async function openBubble(bubbles: SessionBubbles, session: AgentSession): Promise<void> {
  const outcome = await bubbles.open(session.id, revealHidden(session.title));
  if (outcome === 'messages-off') await askForMessages();
  if (outcome === 'bubbles-off') await askForBubbles(bubbles);
  if (outcome === 'not-shown') {
    showToast({
      title: t`Android did not show the bubble`,
      message: t`Look at Bubbles in the notification settings of tsynapse.`,
      tone: 'error',
      action: { label: t`Settings`, onPress: () => bubbles.openSettings() },
    });
  }
}

export function bubbleItems(session: AgentSession): readonly MenuItem[] {
  const { bubbles } = tsynapseNative;
  if (session.archived || !bubbles?.isSupported()) return [];
  const run = () =>
    void openBubble(bubbles, session).catch((failure: unknown) =>
      showFailure(t`Could not open the bubble`, failure),
    );
  return [{ name: 'bubble', label: t`Open as bubble`, icon: MessageCircle, run }];
}

export function removeBubble(sessionId: string, withDraft: boolean): void {
  tsynapseNative.bubbles
    ?.remove(sessionId, withDraft)
    .catch((failure: unknown) => showFailure(t`The bubble was not removed`, failure));
}
