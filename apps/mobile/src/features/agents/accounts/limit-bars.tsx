import type { AgentAccount } from '@tsynapse/api';
import { scale } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { Meter } from '@/components/meter';

import { paceShown } from './limit-pace';
import { limitShown } from './limit-words';

type LimitBarsProps = {
  readonly account: Pick<AgentAccount, 'limits' | 'measuredAt'>;
  readonly now: number;
};

export function LimitBars({ account: { limits, measuredAt }, now }: LimitBarsProps) {
  return (
    <XStack flexWrap="wrap" columnGap="$5" rowGap="$3">
      {limits.map((limit) => (
        <View key={limit.name} flexBasis={scale.width.short} grow={1} shrink={1} minW={0}>
          <Meter {...limitShown(limit, now)} warning={paceShown(limit, { measuredAt, now })} />
        </View>
      ))}
    </XStack>
  );
}
