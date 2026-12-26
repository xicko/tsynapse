import { useEffect, useEffectEvent } from 'react';

import { useHub } from '@/hub/hub-session';

import { useAttachmentStore } from '../attachments/attachment-store';
import { placeOf, reset, uploadAll } from '../attachments/uploads';

export const answerDraft = (approvalId: string, index: number) => `answer/${approvalId}/${index}`;

export function useAnswerAttachments(approvalId: string, count: number, pending: boolean) {
  const hub = useHub();
  const byDraft = useAttachmentStore((state) => state.byDraft);
  const places = Array.from({ length: count }, (_, index) =>
    placeOf(hub, answerDraft(approvalId, index)),
  );
  const attached = places.map(({ draft }) => byDraft[draft] ?? []);
  const forget = useEffectEvent(() => places.forEach(reset));
  useEffect(() => {
    if (!pending) forget();
  }, [pending]);
  return {
    ids: attached.map((items) => items.flatMap(({ id }) => id ?? [])),
    isEmpty: attached.every((items) => items.length === 0),
    isUploaded: attached.every((items) => items.every(({ id }) => id !== undefined)),
    uploadAll: () => places.forEach(uploadAll),
  };
}
