import { useEffect } from 'react';
import { tsynapseNative } from 'tsynapse-native';

import { addToDraft } from '@/drafts/use-draft';
import { sessionDraft } from '@/features/agents/sessions/session-draft';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { chatDraft } from '@/features/notes/chat-draft';
import { useHub } from '@/hub/hub-session';

const { bubbles } = tsynapseNative;
let isTaking = false;

async function takeUnsentAnswers(hubUrl: string): Promise<void> {
  if (!bubbles || isTaking) return;
  isTaking = true;
  try {
    for (const { name, text, sessionId, chatWith } of await bubbles.unsentAnswers()) {
      addToDraft(hubUrl, sessionId ? sessionDraft(sessionId) : chatDraft(chatWith), text);
      bubbles.answerWasTaken(name);
    }
  } finally {
    isTaking = false;
  }
}

export function UnsentAnswers() {
  const { hubUrl } = useHub();
  const isVisible = useAppVisible();

  useEffect(() => {
    if (isVisible) void takeUnsentAnswers(hubUrl);
  }, [isVisible, hubUrl]);

  return null;
}
