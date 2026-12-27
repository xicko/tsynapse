import {
  Button,
  FadeIn,
  Reveal,
  RollingText,
  ScrollingBody,
  SmoothHeight,
  SteadyCaption,
  Swap,
  Text,
} from '@tsynapse/ui';
import { Copy } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import type { ShownProps, SpecimenGroup } from '../specimen';

function useTurns(): readonly [turns: number, turn: () => void] {
  const [turns, setTurns] = useState(0);
  return [turns, () => setTurns(turns + 1)];
}

function Reveals({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  return (
    <YStack gap="$2">
      <Button self="flex-start" onPress={turn}>
        Open and close
      </Button>
      <Reveal open={turns % 2 === 0}>
        <Text>{data.text}</Text>
      </Reveal>
      <Text color="$textMuted">What is below moves along.</Text>
    </YStack>
  );
}

function Heights({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  return (
    <YStack gap="$2">
      <Button self="flex-start" onPress={turn}>
        Longer and shorter
      </Button>
      <SmoothHeight>
        <Text>{turns % 2 === 0 ? data.text : data.line}</Text>
      </SmoothHeight>
    </YStack>
  );
}

function Swaps({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  const shown = data.labels[turns % data.labels.length] ?? '';
  return (
    <YStack gap="$2">
      <Button self="flex-start" onPress={turn}>
        Next
      </Button>
      <Swap at={String(turns)}>
        <Text>{shown}</Text>
      </Swap>
    </YStack>
  );
}

function Rolling({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  return (
    <YStack gap="$2">
      <Button self="flex-start" onPress={turn}>
        Count on
      </Button>
      <RollingText parts={`${(data.count + turns).toLocaleString()} files · ${data.line}`} />
    </YStack>
  );
}

function Fading({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  return (
    <YStack gap="$2">
      <Button self="flex-start" onPress={turn}>
        Again
      </Button>
      <FadeIn key={turns}>
        <Text>{data.line}</Text>
      </FadeIn>
    </YStack>
  );
}

function Captions({ data }: ShownProps) {
  const [turns, turn] = useTurns();
  const [first = '', ...others] = data.labels;
  return (
    <Button self="flex-start" onPress={turn}>
      <SteadyCaption
        icon={Copy}
        shown={turns % 2 === 0 ? first : (others[0] ?? first)}
        others={data.labels}
      />
    </Button>
  );
}

function Bodies({ data }: ShownProps) {
  return (
    <View height="$12" borderWidth="$line.hairline" borderColor="$borderColor">
      <ScrollingBody>
        <Text>{data.text}</Text>
      </ScrollingBody>
    </View>
  );
}

export const motions: SpecimenGroup = {
  title: 'Motion',
  specimens: [
    { name: 'Reveal', Shown: Reveals },
    { name: 'SmoothHeight', Shown: Heights },
    { name: 'Swap', Shown: Swaps },
    { name: 'RollingText', Shown: Rolling },
    { name: 'FadeIn', Shown: Fading },
    { name: 'SteadyCaption', Shown: Captions },
    { name: 'ScrollingBody', Shown: Bodies },
  ],
};
