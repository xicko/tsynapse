import type { AgentSession } from '@tsynapse/api';
import { Split } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Reveal } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { Fact, Facts } from '@/components/facts';
import { Notice } from '@/components/notice';
import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useSheetOpen } from '@/components/use-sheet-open';
import { useDraft } from '@/drafts/use-draft';
import { WakeOffer } from '@/features/files/wake-offer';
import { failureMessage } from '@/hub/failure';

import { MultilineField } from '../multiline-field';
import { openSession } from '../open-agent';
import { agentWords } from '../running-model';
import { useSession } from '../sessions/session-queries';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';
import { useSessionProvider } from '../use-providers';

import { useFork, useForkPoint, type Answer } from './fork-queries';
import { filesWords, obstacleWords } from './fork-words';

const sheetId = 'fork-sheet';
const messageLimit = 100_000;

declare module 'react-native-actions-sheet' {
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
          title={`${name} is not connected`}
          message="The new session can start when the computer is back."
        />
      </Reveal>
      <WakeOffer computer={computer} inGap="$4" then="Then the new session can start." />
      <Reveal open={!isAway && reason !== undefined} inGap="$4">
        <Notice title="No session can go on from here" message={reason} />
      </Reveal>
      <Reveal open={failure !== undefined} inGap="$4">
        <YStack gap="$2">
          <Notice tone="error" title={`Could not ask ${name}`} message={failure} />
          <Button busy={isAsking} onPress={askAgain}>
            Try again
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
  const open = useSheetOpen();
  const form = useSheetForm({
    sheetId,
    fields: ['prompt'],
    failed: 'The new session did not start',
  });

  const start = () => {
    if (found.isBlocked) return;
    if (text.trim() === '') {
      form.report({ prompt: 'Write what the agent does next.' });
      return;
    }
    void form.save(async () => {
      const made = await mutateAsync({ prompt: text, key: keyFor(text) });
      forgetIfStill(text);
      if (!open.current) {
        return { title: 'The new session started', message: revealHidden(made.title) };
      }
      await SheetManager.hide(sheetId);
      openSession(made.id);
      return undefined;
    });
  };

  return (
    <>
      <SheetScroll>
        <Obstacle found={found} />
        <Text fontSize="$3" color="$textMuted">
          It knows everything up to this answer and nothing after it. This session stays as it is.
        </Text>
        <YStack gap="$1">
          <Text fontWeight="600">Files are not taken back</Text>
          <Text fontSize="$3" color="$textMuted">
            {filesWords(session)}
          </Text>
        </YStack>
        <Facts>
          <Fact label="Computer">{found.name}</Fact>
          <Fact label="Agent">{agentWords(session, provider)}</Fact>
        </Facts>
        <MultilineField
          label="First message"
          value={text}
          error={form.problems.prompt}
          onChangeText={(typed) => {
            form.forget('prompt');
            setText(typed);
          }}
          onSubmit={start}
          maxLength={messageLimit}
          minH={88}
          tallest={200}
        />
      </SheetScroll>
      <FormButtons
        submitLabel="Start"
        busyLabel="Starting…"
        icon={Split}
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
    <BottomSheet id={sheetId} title="Go on from here" subtitle="In a new session">
      {session ? <ForkForm session={session} answer={answer} /> : null}
    </BottomSheet>
  );
}

export function ForkSheet({ payload }: SheetProps<'fork-sheet'>) {
  return payload ? <AnswerSheet {...payload} /> : null;
}
