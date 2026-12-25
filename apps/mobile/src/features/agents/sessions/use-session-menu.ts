import type { AgentSession } from '@tsynapse/api';
import {
  Archive,
  ArchiveRestore,
  CalendarClock,
  PenLine,
  Pin,
  PinOff,
  Trash2,
  type X,
} from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { leaveShown } from '@/navigation/details/leave-shown';

import { bubbleItems } from '../bubbles/open-bubble';
import { useOrganizing } from '../organize/use-organizing';
import { useSendLater } from '../queue/use-send-later';

import { useSessionRemoval } from './use-session-removal';

type Words = { readonly label: string; readonly icon: typeof X };

export function pinWords(pinned: boolean): Words {
  return pinned ? { label: 'Unpin', icon: PinOff } : { label: 'Pin', icon: Pin };
}

export function archiveWords(archived: boolean): Words {
  return archived
    ? { label: 'Back to the list', icon: ArchiveRestore }
    : { label: 'Archive', icon: Archive };
}

export function useSessionMenu(session: AgentSession, shown = false): readonly MenuItem[] {
  const { possible, blocked, askAndRemove } = useSessionRemoval(session);
  const organizing = useOrganizing(session);
  const { pinned, archived, knowsArchive, archiveBlocked } = organizing;
  const sendLater = useSendLater(session);
  if (!possible) return [];
  return [
    { name: 'later', label: 'Send later', icon: CalendarClock, run: sendLater },
    ...bubbleItems(session),
    { name: 'pin', ...pinWords(pinned), run: organizing.togglePinned },
    ...(knowsArchive
      ? [
          { name: 'rename', label: 'Rename', icon: PenLine, run: organizing.rename },
          {
            name: 'archive',
            ...archiveWords(archived),
            blocked: archiveBlocked,
            run: organizing.toggleArchived,
          },
        ]
      : []),
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      blocked,
      run: () => void askAndRemove(shown ? leaveShown() : undefined),
    },
  ];
}
