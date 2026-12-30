import { plural, t } from '@lingui/core/macro';
import type { AgentSession, Job } from '@tsynapse/api';
import { CalendarClock, X } from '@tamagui/lucide-icons';
import { Button, confirm, FadeIn, IconButton, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { FoldedList } from '../agents/folded-list';
import type { Glance } from '../agents/glances/glance';
import { useDeleteJob, useJobs } from '../jobs/jobs-queries';

import { momentWords, whenWords } from './moments';
import { openLater } from './open-later';

function PlannedRow({ job, now }: { readonly job: Job; readonly now: number }) {
  const { mutate: remove, isPending } = useDeleteJob(job);
  const text = job.parameters.agent?.text ?? '';
  const name = revealHidden(text.slice(0, 80));
  const askToRemove = async () => {
    const agreed = await confirm({
      title: t`Remove this planned prompt?`,
      message: t`Its text is deleted: ${name}`,
      confirmLabel: t`Remove`,
      icon: 'delete',
      because: 'lost',
    });
    if (agreed) remove(undefined);
  };
  return (
    <XStack items="center" gap="$1">
      <Button
        look="ghost"
        aria-label={t`Edit: ${name}, ${{ when: whenWords(job, now) }}`}
        flex={1}
        minW={0}
        height="auto"
        minH="$true"
        px="$2"
        py="$1"
        justify="flex-start"
        disabled={isPending}
        onPress={() => openLater({ kind: 'job', job })}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <CalendarClock size="$icon.small" color="$textMuted" />
          <YStack grow={1} shrink={1} flexBasis={0} minW={0}>
            <Text text="left" fontSize="$2" fontWeight="600" color="$textMuted">
              {whenWords(job, now)}
            </Text>
            <PlainText text="left" fontSize="$2" color="$color" numberOfLines={1}>
              {text}
            </PlainText>
          </YStack>
        </XStack>
      </Button>
      <IconButton
        label={t`Remove: ${name}`}
        icon={X}
        iconSize="$icon.standard"
        busy={isPending}
        disabled={isPending}
        onPress={() => void askToRemove()}
      />
    </XStack>
  );
}

function usePlanned(session: AgentSession): readonly Job[] {
  const query = useJobs();
  useTellMissing(query, t`planned messages`);
  return (query.data ?? [])
    .filter(
      ({ enabled, nextRunAt, parameters }) =>
        enabled && nextRunAt && parameters.agent?.sessionId === session.id,
    )
    .sort((a, b) => Date.parse(a.nextRunAt ?? '') - Date.parse(b.nextRunAt ?? ''));
}

function PlannedPrompts({ session }: { readonly session: AgentSession }) {
  const now = useNow();
  const planned = usePlanned(session);
  const [next] = planned;
  if (!next) return null;
  const title =
    next.nextRunAt && planned.length > 1
      ? t`${{ count: planned.length }} planned, next: ${{ moment: momentWords(next.nextRunAt, now) }}`
      : undefined;
  return (
    <FoldedList title={title} count={planned.length} mayFold={false}>
      {planned.map((job) => (
        <FadeIn key={job.id}>
          <PlannedRow job={job} now={now} />
        </FadeIn>
      ))}
    </FoldedList>
  );
}

export function usePlannedGlance(session: AgentSession): Glance | undefined {
  const { length } = usePlanned(session);
  if (length === 0) return undefined;
  return {
    name: 'planned',
    icon: CalendarClock,
    count: length,
    words: plural(length, { one: '# planned', other: '# planned' }),
    opened: <PlannedPrompts session={session} />,
  };
}
