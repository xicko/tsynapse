import { ChevronRight, Cpu } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Text, XStack } from 'tamagui';

import { loadHref } from '../agent-routes';
import { useComputers } from '../use-computers';

import { useAgentLoad } from './load-queries';
import { takenBy, takenShown } from './load-words';

const lookInterval = 10_000;

export function LoadStrip() {
  const { data } = useAgentLoad({ every: lookInterval });
  const { nameOf } = useComputers();
  const taken = data ? takenBy(data) : [];
  const words = `Agents take ${takenShown(taken, nameOf)}`;
  return (
    <Reveal open={taken.length > 0}>
      <Button
        look="ghost"
        height={44}
        px="$1"
        justify="flex-start"
        aria-label={`${words}. Show what each one takes`}
        onPress={() => router.push(loadHref)}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Cpu size={16} color="$textMuted" />
          <Text
            shrink={1}
            fontSize="$2"
            color="$textMuted"
            numberOfLines={1}
            fontVariant={['tabular-nums']}
          >
            {words}
          </Text>
          <ChevronRight size={16} color="$textFaint" />
        </XStack>
      </Button>
    </Reveal>
  );
}
