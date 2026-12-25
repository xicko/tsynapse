import { addToDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';

import { mostAttachments, type Attached } from '../attachments/attachment';
import { useAttachmentStore } from '../attachments/attachment-store';
import { attachedIn } from '../attachments/uploads';
import { usePlace } from '../attachments/use-attachments';
import { sessionDraft } from '../sessions/session-draft';

export function useComposerDraft(sessionId: string) {
  const { hubUrl } = useHub();
  const name = sessionDraft(sessionId);
  const place = usePlace(name);
  return (text: string, attached: readonly Attached[]) => {
    if (text.trim() !== '') addToDraft(hubUrl, name, text);
    const before = attachedIn(place);
    const added = attached.filter(({ key }) => !before.some((item) => item.key === key));
    if (added.length === 0) return;
    const { keep } = useAttachmentStore.getState();
    keep(place.draft, [...before, ...added].slice(0, mostAttachments));
  };
}
