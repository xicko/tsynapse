import type { VitalHistory } from '@tsynapse/api';
import { ThinLine } from '@tsynapse/ui/content/thin-line';
import { useMemo } from 'react';
import { Text, View, XStack } from 'tamagui';

import { lineOf, type VitalPart } from './vital-line';

type LastHourProps = { readonly part: VitalPart; readonly history: VitalHistory | undefined };

function LastHour({ part, history }: LastHourProps) {
  const line = useMemo(() => history && lineOf(part, history), [part, history]);
  return line ? <ThinLine {...line} /> : <View flex={1} />;
}

type VitalRowProps = {
  readonly label: string;
  readonly value: string;
  readonly said?: string | undefined;
  readonly isKnown?: boolean;
  readonly lines?: number;
  readonly line?: LastHourProps;
};

export function VitalRow({ label, value, said, isKnown = true, lines = 1, line }: VitalRowProps) {
  return (
    <XStack items="center" gap="$3" minH={lines > 1 ? 48 : 36}>
      <Text width={92} shrink={0} fontSize="$3" color="$textMuted">
        {label}
      </Text>
      {line ? <LastHour {...line} /> : <View flex={1} />}
      <Text
        width={132}
        shrink={0}
        text="right"
        fontSize="$3"
        fontWeight={isKnown ? '500' : '400'}
        color={isKnown ? '$color' : '$textMuted'}
        fontVariant={['tabular-nums']}
        aria-label={said}
      >
        {value}
      </Text>
    </XStack>
  );
}
