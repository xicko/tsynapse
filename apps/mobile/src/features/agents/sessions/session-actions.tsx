import type { AgentSession } from '@tsynapse/api';
import { CalendarClock, PenLine, Trash2 } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Text, XStack, YStack } from 'tamagui';

import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';

import { bubbleItems } from '../bubbles/open-bubble';
import { useOrganizing } from '../organize/use-organizing';
import { useSendLater } from '../queue/use-send-later';

import { archiveWords, pinWords, projectItems } from './use-session-menu';
import { useSessionRemoval } from './use-session-removal';

const placeTexts = {
  pinned: 'Pinned: on top of the list, and never removed because of its age.',
  archived: 'Archived: not in the list. It comes back with the next message.',
} as const;

function leavePage(): () => void {
  return hasDetails() ? leaveShown() : () => router.dismissTo('/agents');
}

function Place({ children }: { readonly children: string | undefined }) {
  return (
    <Reveal open={children !== undefined} inGap="$2">
      <Text fontSize="$2" color="$textMuted">
        {children}
      </Text>
    </Reveal>
  );
}

export function SessionActions({ session }: { readonly session: AgentSession }) {
  const { possible, blocked, askAndRemove, removing } = useSessionRemoval(session);
  const { pinned, archived, knowsArchive, changing, archiveBlocked, ...organizing } =
    useOrganizing(session);
  const sendLater = useSendLater(session);
  if (!possible) return null;
  const pin = pinWords(pinned);
  const archive = archiveWords(archived);
  return (
    <YStack gap="$2" pt="$2">
      <XStack gap="$2" flexWrap="wrap">
        <Button icon={CalendarClock} aria-haspopup="dialog" onPress={sendLater}>
          Send later
        </Button>
        <Button icon={pin.icon} disabled={changing} onPress={organizing.togglePinned}>
          {pin.label}
        </Button>
        {knowsArchive ? (
          <>
            <Button icon={PenLine} onPress={organizing.rename}>
              Rename
            </Button>
            <Button
              icon={archive.icon}
              disabled={changing || archiveBlocked !== undefined}
              onPress={organizing.toggleArchived}
            >
              {archive.label}
            </Button>
          </>
        ) : null}
        {[...projectItems(session, organizing), ...bubbleItems(session)].map(
          ({ name, label, icon, run }) => (
            <Button key={name} {...(icon ? { icon } : {})} onPress={run}>
              {label}
            </Button>
          ),
        )}
        <Button
          icon={Trash2}
          busy={removing}
          disabled={blocked !== undefined}
          onPress={() => void askAndRemove(leavePage())}
        >
          Delete
        </Button>
      </XStack>
      <Place>{pinned ? placeTexts.pinned : archived ? placeTexts.archived : undefined}</Place>
      {blocked ? (
        <Text fontSize="$2" color="$textMuted">
          {`${blocked} to ${knowsArchive ? 'archive or delete' : 'delete'} the session.`}
        </Text>
      ) : null}
    </YStack>
  );
}
