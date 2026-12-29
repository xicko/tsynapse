import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { CalendarClock, PenLine, Trash2 } from '@tamagui/lucide-icons';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { XStack, YStack } from 'tamagui';

import { hasDetails } from '@/navigation/layout-store';

import { bubbleItems } from '../bubbles/open-bubble';
import { useOrganizing } from '../organize/use-organizing';
import { isOpinion } from '../overview/arrange-sessions';
import { useSendLater } from '../queue/use-send-later';
import { leaveSession } from '../sides/shown-sides';
import { windowItems } from '../window/window-items';

import { useExportItem } from './use-export-item';
import { archiveWords, pinWords, projectItems } from './use-session-menu';
import { useSessionRemoval } from './use-session-removal';

const placeTexts = {
  pinned: t`Pinned: on top of the list, and never removed because of its age.`,
  archived: t`Archived: not in the list. The next message brings it back.`,
} as const;

function leavePage(sessionId: string): () => void {
  return hasDetails() ? leaveSession(sessionId) : () => router.dismissTo('/agents');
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

type OrganizeButtonsProps = {
  readonly session: AgentSession;
  readonly organizing: ReturnType<typeof useOrganizing>;
};

function OrganizeButtons({ session, organizing }: OrganizeButtonsProps) {
  const { pinned, archived, knowsArchive, changing, archiveBlocked } = organizing;
  const sendLater = useSendLater(session);
  const exported = useExportItem(session);
  const pin = pinWords(pinned);
  const archive = archiveWords(archived);
  return (
    <>
      <Button icon={CalendarClock} aria-haspopup="dialog" onPress={sendLater}>
        {t`Send later`}
      </Button>
      <Button icon={pin.icon} disabled={changing} onPress={organizing.togglePinned}>
        {pin.label}
      </Button>
      {knowsArchive ? (
        <>
          <Button icon={PenLine} onPress={organizing.rename}>
            {t`Rename`}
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
      {[
        ...projectItems(session, organizing),
        ...windowItems(session.id),
        ...bubbleItems(session),
        exported,
      ].map(({ name, label, icon, run }) => (
        <Button key={name} {...(icon ? { icon } : {})} onPress={run}>
          {label}
        </Button>
      ))}
    </>
  );
}

export function SessionActions({ session }: { readonly session: AgentSession }) {
  const { possible, blocked, askAndRemove, removing } = useSessionRemoval(session);
  const organizing = useOrganizing(session);
  const { pinned, archived, knowsArchive } = organizing;
  if (!possible) return null;
  return (
    <YStack gap="$2" pt="$2">
      <XStack gap="$2" flexWrap="wrap">
        {isOpinion(session) ? null : <OrganizeButtons session={session} organizing={organizing} />}
        <Button
          icon={Trash2}
          busy={removing}
          disabled={blocked !== undefined}
          onPress={() => void askAndRemove(leavePage(session.id))}
        >
          {t`Delete`}
        </Button>
      </XStack>
      <Place>{pinned ? placeTexts.pinned : archived ? placeTexts.archived : undefined}</Place>
      {blocked ? (
        <Text fontSize="$2" color="$textMuted">
          {knowsArchive
            ? t`Stop the agent first to archive or delete the session.`
            : t`Stop the agent first to delete the session.`}
        </Text>
      ) : null}
    </YStack>
  );
}
