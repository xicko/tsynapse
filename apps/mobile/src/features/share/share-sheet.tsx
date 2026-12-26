import type { AgentSession } from '@tsynapse/api';
import {
  Bot,
  ClipboardCopy,
  Folder,
  MessageCircle,
  MessageCircleQuestion,
  Plus,
} from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row, Section, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useEffect, useRef } from 'react';

import { SheetScroll } from '@/components/sheet-scroll';
import { workplaceName } from '@/features/agents/names';
import { useRecentSessions } from '@/features/agents/overview/overview-queries';
import { stateLabel } from '@/features/agents/session-state';
import { revealHidden } from '@/features/agents/text/plain-text';
import { useComputers } from '@/features/agents/use-computers';
import { useStandstill } from '@/features/agents/use-standstill';
import { useShareText } from '@/features/clipboard/use-share-text';
import { usePageOffer } from '@/features/pages/offer-page';
import { PageComputerRows } from '@/features/pages/page-computer-rows';
import { usePageComputers } from '@/features/pages/page-computers';
import { useHub } from '@/hub/hub-session';
import { closeSheets } from '@/navigation/close-sheets';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { askAbout, discardGiven, giveToAgent, giveToDevices, pageIn, type Given } from './given';

const sheetId = 'share-sheet';
const mostSessions = 8;
const longestPreview = 120;

type Question = {
  readonly given: Given;
  readonly withAgents: boolean;
  readonly withClipboard: boolean;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'share-sheet': SheetDefinition<{ payload: Question }>;
  }
}

export function openShareSheet(question: Question): void {
  void openSheet(sheetId, question);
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

function ComputerChoices({ given, onChoose }: ChoicesProps) {
  const page = pageIn(given);
  const computers = usePageComputers(page !== undefined);
  const offer = usePageOffer();
  if (page === undefined || computers.length === 0) return null;
  return (
    <Section label="Open it on">
      <PageComputerRows
        computers={computers}
        onChoose={(computer) => onChoose(() => offer(page, computer))}
      />
    </Section>
  );
}

function AgentChoices({ given, onChoose }: ChoicesProps) {
  const hub = useHub();
  const now = useNow();
  const computers = useComputers();
  const { standstillOf } = useStandstill();
  const sessions = (useRecentSessions().data ?? []).filter(takesMessages).slice(0, mostSessions);
  return (
    <Section label="Agents">
      <Group>
        <Row
          title="Ask"
          detail="Whoever has room answers"
          icon={MessageCircleQuestion}
          onPress={() => onChoose(() => askAbout(hub, given))}
        />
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
                workplaceName(session),
                stateLabel({ session, standstill, now }),
              ].join(' · ')}
              icon={Bot}
              onPress={() => onChoose(() => giveToAgent(hub, given, session.id))}
            />
          );
        })}
      </Group>
    </Section>
  );
}

function ClipboardChoice({ given, onChoose }: ChoicesProps) {
  const { share } = useShareText();
  const copy = async () => {
    if (await share(given.words)) showToast({ title: 'Copied for your other devices' });
  };
  return (
    <Row
      title="Clipboard"
      detail={
        given.words === given.text
          ? 'For your other devices'
          : 'For your other devices, without the title'
      }
      icon={ClipboardCopy}
      onPress={() => onChoose(() => void copy())}
    />
  );
}

type DeviceChoicesProps = ChoicesProps & { readonly withClipboard: boolean };

function DeviceChoices({ given, withClipboard, onChoose }: DeviceChoicesProps) {
  const { hubUrl } = useHub();
  const toDevices = () => onChoose(() => giveToDevices(hubUrl, given));
  return (
    <Group>
      {given.files.length > 0 ? (
        <Row title="Files" detail="For your devices" icon={Folder} onPress={toDevices} />
      ) : (
        <Row title="Notes" detail="In your next note" icon={MessageCircle} onPress={toDevices} />
      )}
      {withClipboard ? <ClipboardChoice given={given} onChoose={onChoose} /> : null}
    </Group>
  );
}

function ShareChoices({ given, withAgents, withClipboard }: Question) {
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
        <DeviceChoices given={given} withClipboard={withClipboard} onChoose={choose} />
        <ComputerChoices given={given} onChoose={choose} />
        {withAgents ? <AgentChoices given={given} onChoose={choose} /> : null}
      </SheetScroll>
    </BottomSheet>
  );
}

export function ShareSheet({ payload }: SheetProps<'share-sheet'>) {
  return payload ? <ShareChoices {...payload} /> : null;
}
