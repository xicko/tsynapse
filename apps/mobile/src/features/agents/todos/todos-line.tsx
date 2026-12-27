import { ChevronRight, ListTodo } from '@tamagui/lucide-icons';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { openOnTab } from '@/navigation/places';
import { useBelongsHere, type WhenItComes } from '@/queries/arrives-together';

import { partOfAgents } from '../agent-routes';

import { useOpenTodos } from './todo-queries';
import { leftWords } from './todo-words';

export function TodosLine({ onlyIf }: { readonly onlyIf: WhenItComes }) {
  const { data } = useOpenTodos();
  const count = data?.length ?? 0;
  const words = leftWords(count);
  const belongsHere = useBelongsHere(count > 0, onlyIf);
  return (
    <Reveal open={belongsHere} inGap="$5">
      <Button
        look="ghost"
        width="100%"
        height="$true"
        px="$1"
        justify="flex-start"
        aria-label={words}
        onPress={() => openOnTab(partOfAgents('left'))}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <ListTodo size="$icon.standard" color="$textMuted" />
          <Text shrink={1} fontSize="$2" color="$color" numberOfLines={1}>
            {words}
          </Text>
          <ChevronRight size="$icon.standard" color="$textFaint" />
        </XStack>
      </Button>
    </Reveal>
  );
}
