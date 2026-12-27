import type { Problem } from '@tsynapse/api';
import { TriangleAlert } from '@tamagui/lucide-icons';
import { Button, Card, Group, Reveal, Row, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { useCameLate } from '@/queries/arrives-together';
import { useTellMissing } from '@/queries/missing-parts';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useMute, useProblems } from './problems-queries';

type ProblemCardProps = { readonly problem: Problem; readonly label: string; readonly now: number };

function ProblemCard({ problem, label, now }: ProblemCardProps) {
  const mute = useMute();
  const { kind, title, detail, action, since, deviceId, urgent, muted } = problem;
  return (
    <Card testID="problem" gap="$2.5" borderColor={urgent ? '$dangerText' : '$borderColor'}>
      <YStack gap="$1">
        <Text fontSize="$4" fontWeight="600" color={urgent && !muted ? '$dangerText' : '$color'}>
          {title}
        </Text>
        {detail ? <Text color="$color">{detail}</Text> : null}
        <Text color="$color">{action}</Text>
        <Text fontSize="$2" color="$textMuted">
          {[`Found ${timeAgo(since, now)}`, muted ? 'no messages about it' : '']
            .filter(Boolean)
            .join(', ')}
        </Text>
      </YStack>
      <XStack gap="$2" flexWrap="wrap">
        {deviceId ? (
          <Button
            aria-label={`Show the device: ${title}`}
            onPress={() => router.push({ pathname: '/devices/[deviceId]', params: { deviceId } })}
          >
            Show the device
          </Button>
        ) : null}
        <Button
          aria-label={`${muted ? 'Tell me again' : 'Mute'}: ${title}`}
          onPress={() => mute({ kind, label, muted: !muted })}
        >
          {muted ? 'Tell me again' : 'Mute'}
        </Button>
      </XStack>
    </Card>
  );
}

const countOf = (count: number) => (count === 1 ? 'Show 1 thing' : `Show ${count} things`);

export function NeedsAttention() {
  const { query, problems, kinds } = useProblems();
  useTellMissing(query, 'what needs attention');
  const now = useNow();
  const cameLate = useCameLate(problems.length > 0);
  const [isUnfolded, setUnfolded] = useState(false);
  const isFolded = cameLate && !isUnfolded;
  return (
    <Reveal open={problems.length > 0} inGap="$5" follows>
      {isFolded ? (
        <Group>
          <Row
            title="Needs attention"
            detail={countOf(problems.length)}
            icon={TriangleAlert}
            onPress={() => setUnfolded(true)}
          />
        </Group>
      ) : (
        <Section label="Needs attention">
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
      )}
    </Reveal>
  );
}
