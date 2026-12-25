import type { AgentSession } from '@tsynapse/api';
import { GitPullRequest } from '@tamagui/lucide-icons';
import { BottomSheet } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDraft } from '@/drafts/use-draft';

import { useComments } from '../changes/use-comments';
import { isInTurn } from '../live/in-turn';
import { MultilineField } from '../multiline-field';
import { providerName } from '../names';
import { useSendMessage, useSession } from '../sessions/session-queries';
import { ChoiceRow } from '../start/choice-row';
import { isOffered, useSessionProvider } from '../use-providers';

import { publishText, wishLimit, type HowFar, type stepsFor } from './publish-text';

const sheetId = 'publish-sheet';

type PublishRequest = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly offered: ReturnType<typeof stepsFor>;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'publish-sheet': SheetDefinition<{ payload: PublishRequest }>;
  }
}

export function openPublish(request: PublishRequest) {
  void SheetManager.show(sheetId, { payload: request });
}

function useWaitsForTurn(session: AgentSession): boolean {
  const provider = useSessionProvider(session);
  return isInTurn(session) && (provider === undefined || isOffered(provider, 'queue'));
}

function commentsLeft(count: number): string {
  return count === 1
    ? 'Your comment on a line is not sent with this. Send it first when it still matters.'
    : `Your ${count} comments on lines are not sent with this. Send them first when they still matter.`;
}

function PublishForm({ session: opened, offered }: PublishRequest) {
  const { data: session = opened } = useSession(opened.id);
  const [howFar, setHowFar] = useState<HowFar>(offered[0]?.value ?? 'commit');
  const { text: wish, setText, keyFor, forgetIfStill } = useDraft(`publish/${session.id}`);
  const { comments } = useComments(session.id);
  const waits = useWaitsForTurn(session);
  const message = useSendMessage(session.id, () => forgetIfStill(wish));
  const form = useSheetForm({ sheetId, fields: ['text'], failed: 'The agent was not asked' });
  const agent = providerName(session.provider);

  const send = () =>
    void form.save(async () => {
      await message.mutateAsync({
        text: publishText(howFar, wish),
        attachments: [],
        comments: [],
        key: keyFor(wish, howFar),
        when: waits ? 'after_turn' : 'now',
      });
      return {
        title: `${agent} was asked`,
        message: waits ? 'It begins when this turn has ended.' : 'The answer comes in the session.',
      };
    });

  return (
    <>
      <SheetScroll>
        <YStack role="radiogroup" aria-label="How far the agent goes">
          {offered.map(({ value, title, explanation }) => (
            <ChoiceRow
              key={value}
              kind="radio"
              label={title}
              explanation={explanation}
              chosen={value === howFar}
              onPress={() => setHowFar(value)}
            />
          ))}
        </YStack>
        <MultilineField
          label="Anything else (optional)"
          placeholder="For example: open it as a draft"
          value={wish}
          onChangeText={setText}
          onSubmit={send}
          error={form.problems.text}
          maxLength={wishLimit}
          minH={64}
          tallest={160}
        />
        <Text fontSize="$2" color="$textMuted">
          {`${agent} does this ${waits ? 'after the turn that runs now' : 'right away'}, by the rules of the repository. What it may do without asking you stays as it is.`}
        </Text>
        {comments.length > 0 ? (
          <Text fontSize="$2" color="$warningText">
            {commentsLeft(comments.length)}
          </Text>
        ) : null}
      </SheetScroll>
      <FormButtons
        submitLabel="Ask the agent"
        busyLabel="Sending…"
        icon={GitPullRequest}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={send}
      />
    </>
  );
}

export function PublishSheet({ payload }: SheetProps<'publish-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title="Commit and publish the work"
      subtitle={payload && `On ${payload.computer}`}
    >
      {payload ? <PublishForm {...payload} /> : null}
    </BottomSheet>
  );
}
