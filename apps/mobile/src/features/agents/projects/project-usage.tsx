import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { oneLineOrTwo, Reveal, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { listLookInterval, useAgentLoad } from '../load/load-queries';
import { takenBy, takenInFull, takenShown } from '../load/load-words';
import { useTokenUse } from '../tokens/token-queries';
import { uncountedShown, usedInFull, usedInShort } from '../tokens/token-words';
import { useComputers } from '../use-computers';

type UsageLines = { readonly inShort: readonly string[]; readonly inFull: readonly string[] };

const isTold = (line: string): boolean => line !== '';

export function useProjectUsage({ id, computers }: AgentProject): UsageLines {
  const { data, error, refetch, isLoading } = useAgentLoad({ every: listLookInterval });
  useTellMissing({ data, error, refetch, isLoading, holdsPage: false }, t`what agents take`);
  const { nameOf } = useComputers();
  const used = useTokenUse(id);
  const now = useNow();
  const taken = data ? takenBy(data, ({ projectId }) => projectId === id) : [];
  const isAnywhereElse = computers.length > 1;
  const inFull = taken.map((one) =>
    takenInFull(one, isAnywhereElse ? nameOf(one.nodeId) : undefined),
  );
  return {
    inShort: [
      inFull.length > 1 ? takenShown(taken, nameOf) : (inFull[0] ?? ''),
      used ? usedInShort(used) : '',
    ].filter(isTold),
    inFull: [
      ...inFull,
      ...(used ? [usedInFull(used, now), uncountedShown(used, nameOf)] : []),
    ].filter(isTold),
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
            numberOfLines={oneLineOrTwo()}
            fontVariant={['tabular-nums']}
          >
            {line}
          </Text>
        ))}
      </YStack>
    </Reveal>
  );
}
