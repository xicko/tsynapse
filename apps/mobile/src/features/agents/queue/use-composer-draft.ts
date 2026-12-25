import { addToDraft } from '@/drafts/use-draft';
import { useHub, type HubSession } from '@/hub/hub-session';

import { mostAttachments, type Attached } from '../attachments/attachment';
import { useAttachmentStore } from '../attachments/attachment-store';
import { attachedIn, placeOf } from '../attachments/uploads';
import { sessionDraft } from '../sessions/session-draft';

type Returned = { readonly text: string; readonly attached: readonly Attached[] };

export function returnToComposer(
  hub: Pick<HubSession, 'api' | 'hubUrl'>,
  sessionId: string,
  { text, attached }: Returned,
): void {
  const name = sessionDraft(sessionId);
  const place = placeOf(hub, name);
  if (text.trim() !== '') addToDraft(hub.hubUrl, name, text);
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
