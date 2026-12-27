import { useEffect } from 'react';
import { tsynapseNative, type UnsentAnswer } from 'tsynapse-native';

import { addToDraft, hasDraft, keepKeyOfDraft } from '@/drafts/use-draft';
import { returnToComposer } from '@/features/agents/queue/use-composer-draft';
import { sessionDraft } from '@/features/agents/sessions/session-draft';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { chatDraft } from '@/features/notes/chat-draft';
import { useHub, type HubSession } from '@/hub/hub-session';
import { useHubStore } from '@/hub/hub-store';

const { bubbles } = tsynapseNative;

type Hub = Pick<HubSession, 'api' | 'hubUrl'>;

const draftOf = ({ sessionId, chatWith }: UnsentAnswer) =>
  sessionId ? sessionDraft(sessionId) : chatDraft(chatWith);

function bringBack(hub: Hub, answer: UnsentAnswer): void {
  const { sessionId, key } = answer;
  const text = answer.text.trim();
  if (sessionId) {
    returnToComposer(hub, sessionId, { text, attached: [], ...(key ? { sentAs: key } : {}) });
    return;
  }
  addToDraft(hub.hubUrl, draftOf(answer), text);
  if (key) keepKeyOfDraft(hub.hubUrl, draftOf(answer), text, { key, to: '' });
}

async function takeUnsentAnswers(hub: Hub): Promise<void> {
  if (!bubbles) return;
  for (const answer of await bubbles.unsentAnswers()) {
    if (useHubStore.getState().hubUrl !== hub.hubUrl) return;
    const mayHaveArrived = answer.key !== null;
    if (mayHaveArrived && hasDraft(hub.hubUrl, draftOf(answer))) continue;
    if (bubbles.takeAnswer(answer.name, answer.text)) bringBack(hub, answer);
  }
}

export function UnsentAnswers() {
  const hub = useHub();
  const isVisible = useAppVisible();

  useEffect(() => {
    if (isVisible) void takeUnsentAnswers(hub);
  }, [isVisible, hub]);

  return null;
}
