import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { BottomSheet, Button, Reveal, scale, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { Notice } from '@/components/notice';
import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';
import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { WakeOffer } from '@/features/files/wake-offer';
import { failureMessage } from '@/hub/failure';

import { MultilineField } from '../multiline-field';
import { openSession } from '../open-agent';
import { agentWords } from '../running-model';
import { useSession } from '../sessions/session-queries';
import { useComputers } from '../use-computers';
import { useSessionProvider } from '../use-providers';

import { useFork, useForkPoint, type Answer } from './fork-queries';
import { filesWords, obstacleWords } from './fork-words';

const sheetId = 'fork-sheet';
const messageLimit = 100_000;

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'fork-sheet': SheetDefinition<{ payload: Answer }>;
  }
}

function useObstacle(session: AgentSession, answer: Answer) {
  const computers = useComputers();
  const computer = computers.get(session.nodeId);
  const name = computers.nameOf(session.nodeId);
  const isAway = computer?.connected === false;
  const { data, error, isFetching, refetch } = useForkPoint(answer, !isAway);
  const obstacle = data?.obstacle;
  return {
    computer,
    name,
    isAway,
    isBlocked: isAway || obstacle !== undefined,
    reason: obstacle && obstacleWords(obstacle, session, name),
    failure: error && !isAway ? failureMessage(error) : undefined,
    isAsking: isFetching,
    askAgain: () => void refetch(),
  };
}

function Obstacle({ found }: { readonly found: ReturnType<typeof useObstacle> }) {
  const { computer, name, isAway, reason, failure, isAsking, askAgain } = found;
  return (
    <>
      <Reveal open={isAway} inGap="$4">
        <Notice
          title={t`${name} is not connected`}
          message={t`The new session can start when the computer is back.`}
        />
      </Reveal>
      <WakeOffer computer={computer} inGap="$4" then={t`Then the new session can start.`} />
      <Reveal open={!isAway && reason !== undefined} inGap="$4">
        <Notice title={t`No session can continue from here`} message={reason} />
      </Reveal>
      <Reveal open={failure !== undefined} inGap="$4">
        <YStack gap="$2">
          <Notice tone="error" title={t`Could not ask ${name}`} message={failure} />
          <Button busy={isAsking} onPress={askAgain}>
            {t`Try again`}
          </Button>
        </YStack>
      </Reveal>
    </>
  );
}

type ForkFormProps = { readonly session: AgentSession; readonly answer: Answer };

function ForkForm({ session, answer }: ForkFormProps) {
  const { text, setText, forgetIfStill, keyFor } = useDraft(
    `fork/${answer.sessionId}/${answer.sequence}`,
  );
  const found = useObstacle(session, answer);
  const provider = useSessionProvider(session);
  const { mutateAsync } = useFork(answer);
  const open = useStillShown();
  const form = useSheetForm({
    sheetId,
    fields: ['prompt'],
    failed: t`The new session did not start`,
  });

  const start = () => {
    if (found.isBlocked) return;
    if (text.trim() === '') {
      form.report({ prompt: t`Write what the agent does next.` });
      return;
    }
    void form.save(async () => {
      const made = await mutateAsync({ prompt: text, key: keyFor(text) });
      forgetIfStill(text);
      if (!open.current) {
        return { title: t`The new session started`, message: revealHidden(made.title) };
      }
      await SheetManager.hide(sheetId);
      openSession(made.id);
      return undefined;
    });
  };

  return (
    <>
      <Obstacle found={found} />
      <Text fontSize="$3" color="$textMuted">
        {t`It knows everything up to this answer. This session stays as it is.`}
      </Text>
      <YStack gap="$1">
        <Text fontWeight="600">{t`The files stay as they are`}</Text>
        <Text fontSize="$3" color="$textMuted">
          {filesWords(session)}
        </Text>
      </YStack>
      <Facts>
        <Fact label={t`Computer`} icon="computer">
          {found.name}
        </Fact>
        <Fact label={t`Agent`} icon="agents">
          {agentWords(session, provider)}
        </Fact>
      </Facts>
      <MultilineField
        isDraft
        label={t`First message`}
        value={text}
        error={form.problems.prompt}
        onChangeText={(typed) => {
          form.forget('prompt');
          setText(typed);
        }}
        onSubmit={start}
        maxLength={messageLimit}
        minH={scale.size[11]}
        mostLines={8}
      />
      <FormButtons
        submitLabel={t`Start`}
        icon="fork"
        busy={form.busy}
        disabled={found.isBlocked}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={start}
      />
    </>
  );
}

function AnswerSheet(answer: Answer) {
  const { data: session } = useSession(answer.sessionId);
  return (
    <BottomSheet id={sheetId} title={t`Continue from here`} subtitle={t`In a new session`}>
      {session ? <ForkForm session={session} answer={answer} /> : null}
    </BottomSheet>
  );
}

export function ForkSheet({ payload }: SheetProps<'fork-sheet'>) {
  return payload ? <AnswerSheet {...payload} /> : null;
}
