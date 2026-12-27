import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';

import { isSameLine, useCommentStore, type LineComment } from './comment-store';
import { withComments } from './comment-text';

const none: readonly LineComment[] = [];

export function useComments(sessionId: string) {
  const { hubUrl } = useHub();
  const session = `${hubUrl}/${sessionId}`;
  const comments = useCommentStore(({ bySession }) => bySession[session]) ?? none;
  const change = (next: (before: readonly LineComment[]) => readonly LineComment[]) => {
    const { bySession, keep } = useCommentStore.getState();
    keep(session, next(bySession[session] ?? none));
  };
  return {
    comments,
    size: withComments(' ', comments).length,
    put: (comment: LineComment, instead?: LineComment) =>
      change((before) => [
        ...before.filter((other) => other !== instead && !isSameLine(other, comment)),
        comment,
      ]),
    remove: (comment: LineComment) => {
      change((before) => before.filter((other) => !isSameLine(other, comment)));
      const bringBack = () =>
        change((now) =>
          now.some((other) => isSameLine(other, comment)) ? now : [...now, comment],
        );
      showToast({
        title: t`Comment removed`,
        action: { label: t`Undo`, onPress: bringBack },
      });
    },
    forgetSent: (sent: readonly LineComment[]) =>
      change((before) => before.filter((comment) => !sent.includes(comment))),
  };
}
