import type { AgentSession } from '@tsynapse/api';
import { Bot, Folder, MessageCircle, Plus } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row, Section } from '@tsynapse/ui';
import { useEffect, useRef } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';
import { folderName } from '@/features/agents/names';
import { useRecentSessions } from '@/features/agents/overview/overview-queries';
import { stateLabel } from '@/features/agents/session-state';
import { revealHidden } from '@/features/agents/text/plain-text';
import { useComputers } from '@/features/agents/use-computers';
import { useStandstill } from '@/features/agents/use-standstill';
import { useHub } from '@/hub/hub-session';
import { closeSheets } from '@/navigation/close-sheets';
import { useNow } from '@/time/use-now';

import { discardGiven, giveToAgent, giveToDevices, type Given } from './given';

const sheetId = 'share-sheet';
const mostSessions = 8;
const longestPreview = 120;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'share-sheet': SheetDefinition<{ payload: Given }>;
  }
}

export function openShareSheet(given: Given): void {
  void SheetManager.show(sheetId, { payload: given });
}

function describe({ files, text, caption }: Given): string {
  const words = (text || caption).replace(/\s+/g, ' ').slice(0, longestPreview);
  const [first] = files;
  if (!first) return words;
  return files.length === 1 ? first.name : `${files.length} files`;
}

const takesMessages = ({ worktree, archived }: AgentSession) => !worktree?.removed && !archived;

type ChoicesProps = {
  readonly given: Given;
  readonly onChoose: (give: () => void) => void;
};

function Choices({ given, onChoose }: ChoicesProps) {
  const hub = useHub();
  const now = useNow();
  const computers = useComputers();
  const { standstillOf } = useStandstill();
  const sessions = (useRecentSessions().data ?? []).filter(takesMessages).slice(0, mostSessions);
  const toDevices = () => onChoose(() => giveToDevices(hub.hubUrl, given));
  return (
    <>
      <Group>
        {given.files.length > 0 ? (
          <Row title="Files" detail="For your devices" icon={Folder} onPress={toDevices} />
        ) : (
          <Row title="Notes" detail="In your next note" icon={MessageCircle} onPress={toDevices} />
        )}
      </Group>
      <Section label="Agents">
        <Group>
          <Row
            title="New agent"
            detail="In its first prompt"
            icon={Plus}
            onPress={() => onChoose(() => giveToAgent(hub, given))}
          />
          {sessions.map((session) => {
            const standstill = standstillOf(session, now);
            return (
              <Row
                key={session.id}
                title={revealHidden(session.title)}
                titleLines={1}
                detail={[
                  computers.nameOf(session.nodeId),
                  folderName(session.directory),
                  stateLabel({ session, standstill, now }),
                ].join(' · ')}
                icon={Bot}
                onPress={() => onChoose(() => giveToAgent(hub, given, session.id))}
              />
            );
          })}
        </Group>
      </Section>
    </>
  );
}

function ShareChoices({ given }: { readonly given: Given }) {
  const chosen = useRef(false);

  useEffect(
    () => () => {
      if (!chosen.current) discardGiven(given);
    },
    [given],
  );

  const choose = (give: () => void) => {
    if (chosen.current) return;
    chosen.current = true;
    void closeSheets().then(give);
  };

  return (
    <BottomSheet id={sheetId} title="Where should it go?" subtitle={describe(given)}>
      <SheetScroll>
        <Choices given={given} onChoose={choose} />
      </SheetScroll>
    </BottomSheet>
  );
}

export function ShareSheet({ payload }: SheetProps<'share-sheet'>) {
  return payload ? <ShareChoices given={payload} /> : null;
}
