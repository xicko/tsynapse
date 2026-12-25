import type { AgentSession } from '@tsynapse/api';
import { MessageCircle } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';
import { tsynapseNative, type SessionBubbles } from 'tsynapse-native';

import { showFailure } from '@/hub/show-failure';

import { revealHidden } from '../text/plain-text';

async function askForMessages(): Promise<void> {
  const agrees = await confirm({
    title: 'Notifications are off',
    message: 'A bubble is a notification that floats over other apps. Allow notifications first.',
    confirmLabel: 'Allow notifications',
  });
  if (agrees) await tsynapseNative.services?.allowNotifications();
}

async function askForBubbles(bubbles: SessionBubbles): Promise<void> {
  const agrees = await confirm({
    title: 'Bubbles are off for tsynapse',
    message:
      'Android shows them only after you allow it. Choose "All conversations can bubble" and come back, then the bubble opens by itself.',
    confirmLabel: 'Open the settings',
  });
  if (!agrees || bubbles.openSettings()) return;
  showToast({
    title: 'The settings did not open',
    message: 'Look for Bubbles in the notification settings of Android.',
    tone: 'error',
  });
}

async function openBubble(bubbles: SessionBubbles, session: AgentSession): Promise<void> {
  const outcome = await bubbles.open(session.id, revealHidden(session.title));
  if (outcome === 'messages-off') await askForMessages();
  if (outcome === 'bubbles-off') await askForBubbles(bubbles);
  if (outcome === 'not-shown') {
    showToast({
      title: 'Android did not show the bubble',
      message: 'Look at Bubbles in the notification settings of tsynapse.',
      tone: 'error',
      action: { label: 'Settings', onPress: () => bubbles.openSettings() },
    });
  }
}

export function bubbleItems(session: AgentSession): readonly MenuItem[] {
  const { bubbles } = tsynapseNative;
  if (session.archived || !bubbles?.isSupported()) return [];
  const run = () =>
    void openBubble(bubbles, session).catch((failure: unknown) =>
      showFailure('The bubble did not open', failure),
    );
  return [{ name: 'bubble', label: 'Open as bubble', icon: MessageCircle, run }];
}

export function removeBubble(sessionId: string, withDraft: boolean): void {
  tsynapseNative.bubbles
    ?.remove(sessionId, withDraft)
    .catch((failure: unknown) => showFailure('The bubble was not removed', failure));
}
