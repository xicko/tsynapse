import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { BottomSheet, Group, Row, Section, showToast } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useEffect, useRef } from 'react';

import { revealHidden } from '@/components/plain-text';
import { workplaceName } from '@/features/agents/names';
import { useRecentSessions } from '@/features/agents/overview/overview-queries';
import { stateLabel } from '@/features/agents/session-state';
import { useComputers } from '@/features/agents/use-computers';
import { useStandstill } from '@/features/agents/use-standstill';
import { useSharePicture } from '@/features/clipboard/use-share-picture';
import { useShareText } from '@/features/clipboard/use-share-text';
import { usePageOffer } from '@/features/pages/offer-page';
import { PageComputerRows } from '@/features/pages/page-computer-rows';
import { usePageComputers } from '@/features/pages/page-computers';
import { useHub } from '@/hub/hub-session';
import { closeSheets } from '@/navigation/close-sheets';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { contentOf } from './content-of';
import {
  askAbout,
  discardGiven,
  giveToAgent,
  giveToDevices,
  pageIn,
  pictureIn,
  type Given,
} from './given';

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
  return files.length > 1 ? plural(files.length, { other: '# files' }) : first.name;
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
    <Section label={t`Open it on`}>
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
  const recent = useRecentSessions();
  useTellMissing(recent, t`recent agents`);
  const sessions = (recent.data ?? []).filter(takesMessages).slice(0, mostSessions);
  return (
    <Section label={t`Agents`}>
      <Group>
        <Row
          title={t`Ask`}
          detail={t`Whoever has usage left answers`}
          icon="question"
          onPress={() => onChoose(() => askAbout(hub, given))}
        />
        <Row
          title={t`New agent`}
          detail={t`In its first prompt`}
          icon="add"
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
              icon="agents"
              onPress={() => onChoose(() => giveToAgent(hub, given, session.id))}
            />
          );
        })}
      </Group>
    </Section>
  );
}

function useCopyForOthers(given: Given): () => Promise<boolean> {
  const { share } = useShareText();
  const { share: sharePicture } = useSharePicture();
  const picture = pictureIn(given);
  return async () => {
    if (!picture) return share(given.words);
    try {
      return await sharePicture(await contentOf(picture.uri));
    } catch {
      showToast({ title: t`Could not open what was shared`, tone: 'error' });
      return false;
    } finally {
      discardGiven(given);
    }
  };
}

function forOthers({ words, text, caption }: Given): string {
  if (caption) return t`For your other devices, no text`;
  return words === text ? t`For your other devices` : t`For your other devices, no title`;
}

function ClipboardChoice({ given, onChoose }: ChoicesProps) {
  const copyForOthers = useCopyForOthers(given);
  const copy = async () => {
    if (await copyForOthers()) showToast({ title: t`Copied for your other devices` });
  };
  return (
    <Row
      title={t`Clipboard`}
      detail={forOthers(given)}
      icon="clipboard"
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
        <Row title={t`Files`} detail={t`For your devices`} icon="folder" onPress={toDevices} />
      ) : (
        <Row title={t`Chat`} detail={t`In your next message`} icon="messages" onPress={toDevices} />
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
    <BottomSheet id={sheetId} title={t`Where should it go?`} subtitle={describe(given)}>
      <DeviceChoices given={given} withClipboard={withClipboard} onChoose={choose} />
      <ComputerChoices given={given} onChoose={choose} />
      {withAgents ? <AgentChoices given={given} onChoose={choose} /> : null}
    </BottomSheet>
  );
}

export function ShareSheet({ payload }: SheetProps<'share-sheet'>) {
  return payload ? <ShareChoices {...payload} /> : null;
}
