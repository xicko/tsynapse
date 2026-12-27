import { useHiddenStore } from '@/changes/hidden-store';
import { useDraftStore } from '@/drafts/draft-store';
import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { forgetSavedQueries } from '@/saved/saved-queries';
import { storage } from '@/storage/storage';

export function startFresh(): void {
  storage.clearAll();
  forgetSavedQueries();
  useDraftStore.setState({ texts: {} });
  useAttachmentStore.setState({ byDraft: {}, doing: {} });
  useWaitingStore.setState({ notes: [], away: false });
  useHiddenStore.setState({ hidden: [] });
  useHubStore.setState(useHubStore.getInitialState(), true);
  useLockStore.setState(useLockStore.getInitialState(), true);
}
