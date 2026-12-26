import { addToDraft, keepKeyOfDraft } from '@/drafts/use-draft';
import { useHub, type HubSession } from '@/hub/hub-session';

import { mostAttachments, type Attached } from '../attachments/attachment';
import { useAttachmentStore } from '../attachments/attachment-store';
import { attachedIn, placeOf } from '../attachments/uploads';
import { extrasOf } from '../sessions/message-request';
import { sessionDraft } from '../sessions/session-draft';

type Returned = {
  readonly text: string;
  readonly attached: readonly Attached[];
  readonly sentAs?: string;
};

export function returnToComposer(
  hub: Pick<HubSession, 'api' | 'hubUrl'>,
  sessionId: string,
  { text, attached, sentAs }: Returned,
): void {
  const name = sessionDraft(sessionId);
  const place = placeOf(hub, name);
  if (text.trim() !== '') addToDraft(hub.hubUrl, name, text);
  if (sentAs) {
    const to = extrasOf(attached.flatMap(({ id }) => id ?? []));
    keepKeyOfDraft(hub.hubUrl, name, text, { key: sentAs, to });
  }
  const before = attachedIn(place);
  const added = attached.filter(({ key }) => !before.some((item) => item.key === key));
  if (added.length === 0) return;
  const { keep } = useAttachmentStore.getState();
  keep(place.draft, [...before, ...added].slice(0, mostAttachments));
}

export function useComposerDraft(sessionId: string) {
  const hub = useHub();
  return (text: string, attached: readonly Attached[]) =>
    returnToComposer(hub, sessionId, { text, attached });
}
