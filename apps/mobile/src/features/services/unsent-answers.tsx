import { useEffect } from 'react';
import { tsynapseNative, type UnsentAnswer } from 'tsynapse-native';

import { useDraftStore } from '@/drafts/draft-store';
import { addToDraft, hasDraft, keepKeyOfDraft } from '@/drafts/use-draft';
import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { useCommentStore } from '@/features/agents/changes/comment-store';
import { isComposerEmpty, returnToComposer } from '@/features/agents/queue/use-composer-draft';
import { sessionDraft } from '@/features/agents/sessions/session-draft';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { chatDraft } from '@/features/notes/chat-draft';
import { useHub, type HubSession } from '@/hub/hub-session';
import { useHubStore } from '@/hub/hub-store';

const { bubbles } = tsynapseNative;
const emptyFor = 1_000;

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

const hasRoom = (hub: Hub, answer: UnsentAnswer) =>
  answer.sessionId
    ? isComposerEmpty(hub, answer.sessionId)
    : !hasDraft(hub.hubUrl, draftOf(answer));

async function takeUnsentAnswers(hub: Hub): Promise<readonly UnsentAnswer[]> {
  const waiting: UnsentAnswer[] = [];
  if (!bubbles) return waiting;
  for (const answer of await bubbles.unsentAnswers()) {
    if (useHubStore.getState().hubUrl !== hub.hubUrl) return [];
    const mayHaveArrived = answer.key !== null;
    if (mayHaveArrived && !hasRoom(hub, answer)) waiting.push(answer);
    else if (bubbles.takeAnswer(answer.name, answer.text)) bringBack(hub, answer);
  }
  return waiting;
}

function keepBringingBack(hub: Hub): () => void {
  let waiting: readonly UnsentAnswer[] = [];
  let timer: ReturnType<typeof setTimeout> | undefined;
  const look = async () => {
    waiting = await takeUnsentAnswers(hub);
  };
  const lookWhenEmpty = () => {
    clearTimeout(timer);
    if (waiting.some((answer) => hasRoom(hub, answer))) {
      timer = setTimeout(() => void look(), emptyFor);
    }
  };
  const stops = [
    useDraftStore.subscribe(lookWhenEmpty),
    useAttachmentStore.subscribe(lookWhenEmpty),
    useCommentStore.subscribe(lookWhenEmpty),
  ];
  void look();
  return () => {
    clearTimeout(timer);
    for (const stop of stops) stop();
  };
}

export function UnsentAnswers() {
  const hub = useHub();
  const isVisible = useAppVisible();

  useEffect(() => (isVisible ? keepBringingBack(hub) : undefined), [isVisible, hub]);

  return null;
}
