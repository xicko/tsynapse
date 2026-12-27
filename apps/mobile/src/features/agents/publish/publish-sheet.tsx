import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';

import { BottomSheet, scale, Text } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDraft } from '@/drafts/use-draft';
import { openSheet } from '@/sheets/open-sheet';

import { useComments } from '../changes/use-comments';
import { isInTurn } from '../live/in-turn';
import { MultilineField } from '../multiline-field';
import { providerName } from '../names';
import { useSendMessage, useSession } from '../sessions/session-queries';
import { isOffered, useSessionProvider } from '../use-providers';

import { publishText, wishLimit, type HowFar, type stepsFor } from './publish-text';

const sheetId = 'publish-sheet';

type PublishRequest = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly offered: ReturnType<typeof stepsFor>;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'publish-sheet': SheetDefinition<{ payload: PublishRequest }>;
  }
}

export function openPublish(request: PublishRequest) {
  void openSheet(sheetId, request);
}

function useWaitsForTurn(session: AgentSession): boolean {
  const provider = useSessionProvider(session);
  return isInTurn(session) && (provider === undefined || isOffered(provider, 'queue'));
}

function commentsLeft(count: number): string {
  return plural(count, {
    one: 'Your comment on a line is not sent with this. Send it first when it still matters.',
    other:
      'Your # comments on lines are not sent with this. Send them first when they still matter.',
  });
}

function PublishForm({ session: opened, offered }: PublishRequest) {
  const { data: session = opened } = useSession(opened.id);
  const [howFar, setHowFar] = useState<HowFar>(offered[0]?.value ?? 'commit');
  const { text: wish, setText, keyFor, forgetIfStill } = useDraft(`publish/${session.id}`);
  const { comments } = useComments(session.id);
  const waits = useWaitsForTurn(session);
  const message = useSendMessage(session.id, () => forgetIfStill(wish));
  const form = useSheetForm({ sheetId, fields: ['text'], failed: t`The agent was not asked` });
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
        title: t`${agent} was asked`,
        message: waits
          ? t`It begins when this turn has ended.`
          : t`The answer comes in the session.`,
      };
    });

  return (
    <>
      <ChoiceList
        label={t`How far the agent goes`}
        choices={offered.map(({ value, title, explanation }) => ({
          value,
          label: title,
          explanation,
        }))}
        selected={howFar}
        onSelect={setHowFar}
      />
      <MultilineField
        isDraft
        label={t`Anything else (optional)`}
        placeholder={t`For example: open it as a draft`}
        value={wish}
        onChangeText={setText}
        onSubmit={send}
        error={form.problems.text}
        maxLength={wishLimit}
        minH={scale.size[9]}
        mostLines={6}
      />
      <Text fontSize="$2" color="$textMuted">
        {waits
          ? t`${agent} does this after the turn that runs now and asks you as before.`
          : t`${agent} does this right away and asks you as before.`}
      </Text>
      {comments.length > 0 ? (
        <Text fontSize="$2" color="$warningText">
          {commentsLeft(comments.length)}
        </Text>
      ) : null}
      <FormButtons
        submitLabel={t`Ask the agent`}
        icon="pullRequest"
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
      title={t`Commit and publish the work`}
      subtitle={payload && t`On ${payload.computer}`}
    >
      {payload ? <PublishForm {...payload} /> : null}
    </BottomSheet>
  );
}
