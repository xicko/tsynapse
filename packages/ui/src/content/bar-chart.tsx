import { View, XStack, YStack } from 'tamagui';

import { Name } from '../components/name';
import { reachable } from '../components/pressable';
import { Reveal, SmoothHeight } from '../components/reveal';
import { Text } from '../components/text';
import { faded } from '../theme/faded';

import { InsteadOfRows, ProblemWithRetry } from './shown/instead';

export type Bar = { readonly key: string; readonly name: string; readonly value: number };

type BarChartProps = {
  readonly label: string;
  readonly bars: readonly Bar[];
  readonly empty: string;
  readonly high?: number;
  readonly format?: (value: number) => string;
  readonly busy?: boolean;
  readonly problem?: string | undefined;
  readonly onRetry?: () => void;
};

const inFull = (value: number) => value.toLocaleString('en');

type BarRowProps = { readonly name: string; readonly shown: string; readonly share: number };

function BarRow({ name, shown, share }: BarRowProps) {
  return (
    <YStack {...reachable} role="listitem" aria-label={`${name}: ${shown}`} gap="$1">
      <XStack items="flex-end" gap="$3">
        <View flex={1} minW="$0">
          <Name fontSize="$3" color="$color" lines={2}>
            {name}
          </Name>
        </View>
        <Text shrink={0} fontSize="$3" fontWeight="600" fontVariant={['tabular-nums']}>
          {shown}
        </Text>
      </XStack>
      <View aria-hidden height="$2">
        {share > 0 ? (
          <View
            height="100%"
            width={`${share * 100}%`}
            minW="$0.5"
            bg="$series1"
            borderStartEndRadius="$1"
            borderEndEndRadius="$1"
          />
        ) : null}
      </View>
    </YStack>
  );
}

export function BarChart({
  label,
  bars,
  empty,
  high = 0,
  format = inFull,
  busy = false,
  problem,
  onRetry,
}: BarChartProps) {
  if (bars.length === 0) {
    return (
      <SmoothHeight>
        <InsteadOfRows busy={busy} problem={problem} empty={empty} onRetry={onRetry} />
      </SmoothHeight>
    );
  }
  const most = bars.reduce((highest, { value }) => Math.max(highest, value), high);
  return (
    <SmoothHeight>
      <Reveal open={Boolean(problem)}>
        <ProblemWithRetry problem={problem} onRetry={onRetry} />
      </Reveal>
      <YStack
        role="list"
        aria-label={label}
        aria-busy={busy}
        gap="$3"
        animation="quick"
        animateOnly={['opacity']}
        opacity={busy ? faded.waiting : 1}
      >
        {bars.map(({ key, name, value }) => (
          <BarRow
            key={key}
            name={name}
            shown={format(value)}
            share={most > 0 ? Math.max(0, value) / most : 0}
          />
        ))}
      </YStack>
    </SmoothHeight>
  );
}
