import { plural, t } from '@lingui/core/macro';
import type { Problem } from '@tsynapse/api';
import { ArrowUpRight, Bell, BellOff, TriangleAlert, Workflow } from '@tamagui/lucide-icons';
import { Button, Card, Section, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import type { ComponentProps } from 'react';
import { XStack, YStack } from 'tamagui';

import { QuietButton, QuietButtons } from '@/components/quiet-button';
import { makeRuleFrom } from '@/features/rules/rule-start';
import { LatePart } from '@/queries/late-part';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { LargestLeft } from './largest-left';
import { useMute, useSettle, useTellProblems } from './problems-queries';

const computerDisk = 'computer-disk';

function LookedAt({ kind, title }: Pick<Problem, 'kind' | 'title'>) {
  const { mutate, isPending } = useSettle(kind);
  return (
    <Button
      look="primary"
      busy={isPending}
      aria-label={t`I have checked this: ${title}`}
      onPress={() => mutate()}
    >
      {t`I have checked this`}
    </Button>
  );
}

type ShowDeviceProps = { readonly deviceId: string; readonly title: string };

function ShowDevice({ deviceId, title }: ShowDeviceProps) {
  return (
    <Button
      look="outline"
      px="$3"
      icon={ArrowUpRight}
      aria-label={t`Show the device: ${title}`}
      onPress={() => router.push({ pathname: '/devices/[deviceId]', params: { deviceId } })}
    >
      {t`Show the device`}
    </Button>
  );
}

type ProblemCardProps = { readonly problem: Problem; readonly label: string; readonly now: number };

function ProblemCard({ problem, label, now }: ProblemCardProps) {
  const mute = useMute();
  const { kind, title, detail, action, since, deviceId, urgent, muted } = problem;
  const ago = timeAgo(since, now);
  const mutes = muted ? t`Tell me again` : t`Mute`;
  return (
    <Card testID="problem" gap="$2.5">
      <YStack gap="$1">
        <Text fontSize="$4" fontWeight="600" color={urgent && !muted ? '$dangerText' : '$color'}>
          {title}
        </Text>
        {detail ? <Text color="$color">{detail}</Text> : null}
        <Text color="$color">{action}</Text>
        <Text fontSize="$2" color="$textMuted">
          {muted ? t`Found ${ago}, no messages about it` : t`Found ${ago}`}
        </Text>
      </YStack>
      {kind === computerDisk && deviceId ? <LargestLeft deviceId={deviceId} /> : null}
      {problem.endsByHand || deviceId ? (
        <XStack flexWrap="wrap" gap="$2">
          {problem.endsByHand ? <LookedAt kind={kind} title={title} /> : null}
          {deviceId ? <ShowDevice deviceId={deviceId} title={title} /> : null}
        </XStack>
      ) : null}
      <QuietActions
        more={t`More for: ${title}`}
        actions={[
          {
            name: 'mute',
            words: mutes,
            label: `${mutes}: ${title}`,
            icon: muted ? Bell : BellOff,
            run: () => mute({ kind, label, muted: !muted }),
          },
          {
            name: 'rule',
            words: t`Make a rule`,
            label: t`Make a rule: ${title}`,
            icon: Workflow,
            opensDialog: true,
            run: () => makeRuleFrom({ trigger: 'problem', problem: kind }),
          },
        ]}
      />
    </Card>
  );
}

const countOf = (count: number) => plural(count, { one: 'Show # thing', other: 'Show # things' });

type NeedsAttentionProps = Pick<ComponentProps<typeof LatePart>, 'onlyIf'>;

export function NeedsAttention({ onlyIf }: NeedsAttentionProps) {
  const { problems, kinds } = useTellProblems();
  const now = useNow();
  return (
    <LatePart
      isHere={problems.length > 0}
      onlyIf={onlyIf}
      label={t`Needs attention`}
      detail={countOf(problems.length)}
      icon={TriangleAlert}
      inGap="$5"
    >
      <Section label={t`Needs attention`}>
        <YStack gap="$2">
          {problems.map((problem) => (
            <ProblemCard
              key={`${problem.kind} ${problem.subject}`}
              problem={problem}
              label={kinds.find(({ kind }) => kind === problem.kind)?.label ?? problem.title}
              now={now}
            />
          ))}
        </YStack>
      </Section>
    </LatePart>
  );
}
