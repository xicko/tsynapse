import { t } from '@lingui/core/macro';
import type { HeldLimit } from '@tsynapse/api';
import { Minus, Plus } from '@tamagui/lucide-icons';
import { Button, FieldNote, IconButton, Reveal, Slider, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { useProblem } from '@/queries/use-problem';

import { asSentence } from '../left-out';

import { useChooseLoadLimit, useLoadLimits } from './limit-queries';
import { automaticWords, limitShown, limitStep, paused, unlimited } from './limit-words';

type ComputerLimitProps = {
  readonly name: string;
  readonly nodeId: string;
  readonly held: HeldLimit;
};

export function ComputerLimit({ name, nodeId, held }: ComputerLimitProps) {
  const { data: limits } = useLoadLimits();
  const { choose, wanted, told, error } = useChooseLoadLimit(nodeId);
  const [slid, setSlid] = useState<number>();
  const problem = useProblem(error);

  const chosen = wanted ?? limits?.items.find((limit) => limit.nodeId === nodeId);
  const settled = chosen?.percent ?? held.percent;
  const percent = slid ?? settled;
  const isAutomatic = slid === undefined && chosen?.percent === undefined;
  const refused = told?.problem || held.problem;
  const automatic = automaticWords({ percent, held, isAutomatic });

  const lower = (Math.ceil(percent / limitStep) - 1) * limitStep;
  const higher = (Math.floor(percent / limitStep) + 1) * limitStep;
  return (
    <YStack gap="$2" testID="computer-limit">
      <XStack justify="space-between" items="baseline" gap="$3">
        <Text shrink={1} fontSize="$3" fontWeight="600">{t`Limit for agents`}</Text>
        <Text fontSize="$5" fontWeight="600" fontVariant={['tabular-nums']}>
          {limitShown(percent)}
        </Text>
      </XStack>
      <XStack items="center" gap="$2">
        <IconButton
          label={t`Less for the agents of ${name}`}
          icon={Minus}
          look="secondary"
          disabled={percent <= paused}
          onPress={() => choose({ percent: Math.max(paused, lower) })}
        />
        <View flex={1}>
          <Slider
            labelShown={false}
            label={t`Limit for the agents of ${name}`}
            value={settled}
            shown={limitShown(percent)}
            step={limitStep}
            testID={`limit-${nodeId}`}
            onSlide={setSlid}
            onChoose={(next) => choose({ percent: next })}
          />
        </View>
        <IconButton
          label={t`More for the agents of ${name}`}
          icon={Plus}
          look="secondary"
          disabled={percent >= unlimited}
          onPress={() => choose({ percent: Math.min(unlimited, higher) })}
        />
      </XStack>
      {automatic ? (
        <Text fontSize="$2" color="$textMuted">
          {automatic}
        </Text>
      ) : null}
      <Reveal open={!isAutomatic} inGap="$2">
        <Button
          look="outline"
          self="flex-start"
          aria-label={t`Back to automatic for ${name}`}
          onPress={() => choose({})}
        >{t`Back to automatic`}</Button>
      </Reveal>
      <FieldNote error={problem ?? (refused ? asSentence(refused) : undefined)} />
    </YStack>
  );
}
