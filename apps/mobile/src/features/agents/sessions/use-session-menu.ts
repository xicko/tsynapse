import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import {
  Archive,
  ArchiveRestore,
  CalendarClock,
  FolderInput,
  PenLine,
  Pin,
  PinOff,
  Trash2,
  UserCheck,
  type X,
} from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { bubbleItems } from '../bubbles/open-bubble';
import { useOrganizing } from '../organize/use-organizing';
import { useSendLater } from '../queue/use-send-later';
import { leaveSession } from '../sides/shown-sides';
import { useBesideItem } from '../sides/use-beside-item';
import { windowItems } from '../window/window-items';

import { useExportItem } from './use-export-item';
import { useSessionRemoval } from './use-session-removal';

type Words = { readonly label: string; readonly icon: typeof X };

export function pinWords(pinned: boolean): Words {
  return pinned ? { label: t`Unpin`, icon: PinOff } : { label: t`Pin`, icon: Pin };
}

export function archiveWords(archived: boolean): Words {
  return archived
    ? { label: t`Back to the list`, icon: ArchiveRestore }
    : { label: t`Archive`, icon: Archive };
}

type Placing = Pick<ReturnType<typeof useOrganizing>, 'move' | 'lead'>;

export function projectItems(session: AgentSession, { move, lead }: Placing): readonly MenuItem[] {
  if (session.projectId === undefined) return [];
  const part = t`Project`;
  return [
    ...(session.role === 'manager'
      ? []
      : [{ name: 'lead', label: t`Make it the manager`, icon: UserCheck, part, run: lead }]),
    { name: 'move', label: t`Move to a project`, icon: FolderInput, part, run: move },
  ];
}

export function useSessionMenu(session: AgentSession, shown = false): readonly MenuItem[] {
  const { possible, blocked, askAndRemove } = useSessionRemoval(session);
  const organizing = useOrganizing(session);
  const { pinned, archived, knowsArchive, archiveBlocked } = organizing;
  const sendLater = useSendLater(session);
  const exported = useExportItem(session);
  const beside = [...useBesideItem(session.id, shown), ...windowItems(session.id)];
  if (!possible) return beside;
  return [
    ...beside,
    { name: 'later', label: t`Send later`, icon: CalendarClock, run: sendLater },
    ...bubbleItems(session),
    { name: 'pin', ...pinWords(pinned), run: organizing.togglePinned },
    ...(knowsArchive
      ? [
          { name: 'rename', label: t`Rename`, icon: PenLine, run: organizing.rename },
          {
            name: 'archive',
            ...archiveWords(archived),
            blocked: archiveBlocked,
            run: organizing.toggleArchived,
          },
        ]
      : []),
    ...projectItems(session, organizing),
    exported,
    {
      name: 'delete',
      label: t`Delete`,
      icon: Trash2,
      danger: true,
      blocked,
      run: () => void askAndRemove(leaveSession(session.id)),
    },
  ];
}
