import type { AgentSession } from '@tsynapse/api';
import { useState } from 'react';

import { placeCaret } from '@/drafts/caret-store';
import { useDraft } from '@/drafts/use-draft';

import { useLaterMessages } from '../sessions/later-queries';
import { sessionDraft } from '../sessions/session-draft';
import { useWaitingMessages } from '../sessions/waiting-queries';

export function useNextMessage(session: AgentSession) {
  const { key, text, setText } = useDraft(sessionDraft(session.id));
  const waiting = useWaitingMessages(session.id).data?.items.length ?? 0;
  const later = useLaterMessages(session.id).messages.length;
  const [passed, setPassed] = useState<string>();
  const rests = session.state === 'idle' && !session.worktree?.removed;
  const suggested = rests ? session.suggestedMessage : undefined;

  const nowPassed = suggested !== undefined && text !== '' ? suggested : passed;
  const kept = suggested === undefined ? undefined : nowPassed;
  if (kept !== passed) setPassed(kept);

  const next = suggested === kept || waiting + later > 0 ? undefined : suggested;
  return {
    next,
    take: () => {
      if (next === undefined) return;
      setText(next);
      placeCaret(key, next.length);
    },
  };
}
