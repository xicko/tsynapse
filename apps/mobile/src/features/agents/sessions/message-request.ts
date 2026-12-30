import type { Api } from '@tsynapse/api';

import type { LineComment } from '../changes/comment-store';
import { explainOlderHub } from '../queue/older-hub';
import type { When } from '../queue/when-choice';

export type MessageRequest = {
  readonly sessionId: string;
  readonly text: string;
  readonly attachments: readonly string[];
  readonly key: string;
  readonly when?: When | undefined;
};

export function extrasOf(
  attachments: readonly string[],
  comments: readonly LineComment[] = [],
): string {
  return comments.length === 0 ? attachments.join() : JSON.stringify([attachments, comments]);
}

export function postMessage(
  api: Api,
  { sessionId, text, attachments, key, when }: MessageRequest,
  signal?: AbortSignal,
) {
  const sent = api.POST('/agent-sessions/{sessionId}/messages', {
    params: { path: { sessionId }, header: { 'Idempotency-Key': key } },
    body: {
      text,
      ...(attachments.length > 0 ? { attachments: [...attachments] } : {}),
      ...(when === 'after_turn' ? { when } : {}),
    },
    ...(signal ? { signal } : {}),
  });
  return when === 'after_turn' ? sent.catch(explainOlderHub) : sent;
}
