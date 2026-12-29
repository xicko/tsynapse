import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Badge, Group, Reveal, Row, RowButton, Text } from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import { View, XStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import type { ShownItem } from '@/navigation/details/shown-item';
import { shortTime } from '@/time/format-time';
import { useItemsOf } from '@/queries/items-of';

import { isRunning } from '../overview/arrange-sessions';
import { hasNews, useSeenStore, type Seen } from '../overview/seen-store';
import { ProjectSessionRow } from '../projects/project-session-row';
import { StateLine } from '../session-state';
import { useUnfoldedStore } from '../text/unfolded-store';

import { useQuestions } from './question-queries';

const unfoldedName = 'questions';

function stateOf(questions: readonly AgentSession[]) {
  const waiting = questions.filter(({ state }) => state === 'waiting').length;
  if (waiting > 0) {
    return {
      label: plural(waiting, { one: '# waits', other: '# wait' }),
      color: '$warningText',
    } as const;
  }
  const atWork = questions.filter(isRunning).length;
  return atWork > 0 ? ({ label: t`${atWork} at work`, color: '$infoText' } as const) : undefined;
}

const newAmong = (questions: readonly AgentSession[], seen: Seen | undefined) =>
  questions.filter((session) => !isRunning(session) && hasNews(session, seen)).length;

type QuestionsCardProps = { readonly sessions: ShownItem; readonly now: number };

export function QuestionsCard({ sessions, now }: QuestionsCardProps) {
  const { hubUrl } = useHub();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const query = useQuestions();
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = query;
  const questions = useItemsOf(query, t`questions`);
  const unfolded = useUnfoldedStore((state) => state.unfolded);
  const toggle = useUnfoldedStore((state) => state.toggle);
  const open = unfolded.has(unfoldedName);
  const state = stateOf(questions);
  const news = newAmong(questions, seen);
  const count = `${questions.length}${hasNextPage ? '+' : ''}`;
  const [newest] = questions;
  const when = newest && shortTime(newest.updatedAt, now);
  const label = [t`Questions, ${count}`, state?.label, news > 0 && t`${news} new`, when];
  return (
    <Group>
      <RowButton
        title={t`Questions`}
        label={label.filter(Boolean).join(', ')}
        expanded={open}
        onPress={() => toggle(unfoldedName)}
      >
        <XStack flex={1} minW={0} minH="$6" items="center" gap="$2">
          <Text fontSize="$4" fontWeight="600">
            {t`Questions`}
          </Text>
          <Text grow={1} fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
            {count}
          </Text>
          {state ? <StateLine {...state} /> : null}
          {news > 0 ? (
            <View>
              <Badge tone="accent">{t`${news} new`}</Badge>
            </View>
          ) : null}
          {state ? null : (
            <Text shrink={0} fontSize="$2" color="$textMuted">
              {when}
            </Text>
          )}
          <FoldArrow open={open} />
        </XStack>
      </RowButton>
      <Reveal open={open} follows>
        {questions.map((session) => (
          <ProjectSessionRow
            key={session.id}
            session={session}
            namesProgram
            shown={sessions.isShown(session.id)}
          />
        ))}
        {hasNextPage ? (
          <Row
            title={t`Show earlier questions`}
            icon="earlier"
            trailing={null}
            busy={isFetchingNextPage}
            onPress={() => void fetchNextPage()}
          />
        ) : null}
      </Reveal>
    </Group>
  );
}
