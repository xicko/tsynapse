import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { useDraft } from '@/drafts/use-draft';

import { openLater } from '@/features/later/open-later';
import { useAttachments } from '../attachments/use-attachments';
import { useComments } from '../changes/use-comments';
import { withComments } from '../changes/comment-text';
import { sessionDraft } from '../sessions/session-draft';

export function useSendLater(session: AgentSession): () => void {
  const { text, forgetIfStill } = useDraft(sessionDraft(session.id));
  const { isEmpty } = useAttachments(sessionDraft(session.id));
  const { comments, forgetSent } = useComments(session.id);
  return () => {
    if (!isEmpty) {
      showToast({
        title: t`Pictures and files cannot wait`,
        message: t`Remove them first. A prompt for later is only text.`,
        tone: 'error',
      });
      return;
    }
    openLater({
      kind: 'session',
      session,
      text: comments.length > 0 ? withComments(text, comments) : text,
      onPlanned: () => {
        forgetIfStill(text);
        forgetSent(comments);
      },
    });
  };
}
