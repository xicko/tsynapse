import type { AgentProject } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { listLookInterval, useAgentLoad } from '../load/load-queries';
import { takenBy, takenInFull, takenShown } from '../load/load-words';
import { useComputers } from '../use-computers';

type UsageLines = { readonly inShort: string; readonly inFull: readonly string[] };

export function useProjectUsage({ id, computers }: AgentProject): UsageLines {
  const { data } = useAgentLoad({ every: listLookInterval });
  const { nameOf } = useComputers();
  const taken = data ? takenBy(data, ({ projectId }) => projectId === id) : [];
  const isAnywhereElse = computers.length > 1;
  const inFull = taken.map((one) =>
    takenInFull(one, isAnywhereElse ? nameOf(one.nodeId) : undefined),
  );
  return {
    inShort: inFull.length > 1 ? takenShown(taken, nameOf) : (inFull[0] ?? ''),
    inFull,
  };
}

type ProjectUsageProps = {
  readonly px?: '$1';
  readonly lines: readonly string[];
  readonly inGap: '$1' | '$2' | '$5';
};

export function ProjectUsage({ px, lines, inGap }: ProjectUsageProps) {
  return (
    <Reveal open={lines.length > 0} inGap={inGap}>
      <YStack px={px} gap="$1">
        {lines.map((line, place) => (
          <Text
            key={place}
            text="left"
            fontSize="$2"
            color="$textMuted"
            numberOfLines={1}
            fontVariant={['tabular-nums']}
          >
            {line}
          </Text>
        ))}
      </YStack>
    </Reveal>
  );
}
