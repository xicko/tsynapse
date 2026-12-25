import type { HeldLimit } from '@tsynapse/api';
import { Minus, Plus } from '@tamagui/lucide-icons';
import { Button, FieldNote, Slider } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { useProblem } from '@/queries/use-problem';

import { asSentence } from '../left-out';

import { useChooseLoadLimit, useLoadLimits } from './limit-queries';
import { limitMeaning, limitShown, limitStep, paused, unlimited } from './limit-words';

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
  const percent = slid ?? chosen?.percent ?? held.percent;
  const isAutomatic = slid === undefined && chosen?.percent === undefined;
  const refused = told?.problem || held.problem;

  const lower = (Math.ceil(percent / limitStep) - 1) * limitStep;
  const higher = (Math.floor(percent / limitStep) + 1) * limitStep;
  return (
    <YStack gap="$1" testID="computer-limit">
      <XStack justify="space-between" items="center" gap="$3" minH={44}>
        <Text shrink={1} fontSize="$3" fontWeight="600">
          Limit for agents
        </Text>
        <XStack items="center" gap="$2">
          {isAutomatic ? null : (
            <Button
              look="ghost"
              height={44}
              px="$2"
              aria-label={`Let ${name} choose the limit`}
              onPress={() => choose({})}
            >
              Automatic
            </Button>
          )}
          <Text fontSize="$5" fontWeight="600" fontVariant={['tabular-nums']}>
            {limitShown(percent)}
          </Text>
        </XStack>
      </XStack>
      <XStack items="center" gap="$2">
        <Button
          icon={Minus}
          width={44}
          height={44}
          p={0}
          disabled={percent <= paused}
          aria-label={`Less for the agents of ${name}`}
          onPress={() => choose({ percent: Math.max(paused, lower) })}
        />
        <View flex={1}>
          <Slider
            label={`Limit for the agents of ${name}`}
            value={percent}
            shown={limitShown(percent)}
            step={limitStep}
            testID={`limit-${nodeId}`}
            onSlide={setSlid}
            onChoose={(next) => choose({ percent: next })}
          />
        </View>
        <Button
          icon={Plus}
          width={44}
          height={44}
          p={0}
          disabled={percent >= unlimited}
          aria-label={`More for the agents of ${name}`}
          onPress={() => choose({ percent: Math.min(unlimited, higher) })}
        />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {limitMeaning({ percent, held, isAutomatic })}
      </Text>
      <FieldNote error={problem ?? (refused ? asSentence(refused) : undefined)} />
    </YStack>
  );
}
