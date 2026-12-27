import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import {
  Button,
  endGoesBelow,
  FadeIn,
  oneLineOrTwo,
  PlatformIcon,
  scale,
  SmoothHeight,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import type { ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { isMissing } from '@/hub/is-missing';
import { hubTooOld } from '@/hub/needs-update';
import { useProblem } from '@/queries/use-problem';
import { sentence } from '@/sentences/sentence';

import { useTellAnswer } from './in-order-of-answers';

type Asked<Data> = {
  readonly data: Data | undefined;
  readonly error: unknown;
  readonly isFetching: boolean;
  readonly refetch: () => unknown;
};

type ComputerAnswerProps<Data> = {
  readonly node: Pick<Node, 'id' | 'displayName' | 'os'>;
  readonly query: Asked<Data>;
  readonly countOf: (data: Data) => string;
  readonly noteOf: (data: Data) => string | undefined;
  readonly children: (data: Data) => ReactNode;
};

export function ComputerAnswer<Data>({
  node,
  query: { data, error, isFetching, refetch },
  countOf,
  noteOf,
  children,
}: ComputerAnswerProps<Data>) {
  const problem = useProblem(error);
  const isHeard = useTellAnswer(node.id, data !== undefined || problem !== undefined);
  const isOlderHub = isMissing(error);
  const said = isOlderHub ? hubTooOld : problem ? sentence(problem) : data && noteOf(data);
  const failed = isOlderHub ? t`Not searched` : t`No answer`;
  const status = problem ? failed : data && countOf(data);
  if (!isHeard) return null;
  return (
    <YStack gap="$2" role="group" aria-label={node.displayName}>
      <XStack items="center" gap="$2" px="$1" minH="$6">
        <PlatformIcon platform={node.os} size={scale.icon.standard} />
        <XStack {...endGoesBelow} flex={1} minW={0} items="center" columnGap="$2">
          <Text
            {...textBeforeAnEnd()}
            role="heading"
            fontWeight="600"
            numberOfLines={oneLineOrTwo()}
          >
            {node.displayName}
          </Text>
          {isFetching ? <Waiting /> : null}
          <Text aria-live="polite" fontSize="$2" color="$textMuted">
            {isFetching ? t`Searching…` : status}
          </Text>
        </XStack>
      </XStack>
      <SmoothHeight>
        <FadeIn key={data ? 'answered' : problem ? 'failed' : 'asked'}>
          <YStack gap="$2">
            {data ? children(data) : null}
            {said ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {said}
              </Text>
            ) : null}
            {problem && !isOlderHub && !isFetching ? (
              <Button
                look="outline"
                self="flex-start"
                aria-label={t`Ask ${{ displayName: node.displayName }} again`}
                onPress={() => void refetch()}
              >{t`Ask again`}</Button>
            ) : null}
          </YStack>
        </FadeIn>
      </SmoothHeight>
    </YStack>
  );
}
