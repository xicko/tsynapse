import { t } from '@lingui/core/macro';
import { Button, IconButton, scale, Text } from '@tsynapse/ui';
import { History } from '@tamagui/lucide-icons';
import { ScrollView } from 'react-native';
import { XStack } from 'tamagui';

import { pickRecentCommand } from './command-history-sheet';
import { suggestionsFor } from './recent-commands';
import { useRemoteStore } from './remote-store';

const widest = scale.width.short;

type CommandSuggestionsProps = {
  readonly deviceId: string;
  readonly typed: string;
  readonly onPick: (text: string) => void;
};

export function CommandSuggestions({ deviceId, typed, onPick }: CommandSuggestionsProps) {
  const commands = useRemoteStore((state) => state.commands);
  if (commands.length === 0) return null;
  const pickFromAll = async () => {
    const text = await pickRecentCommand();
    if (text !== undefined) onPick(text);
  };
  return (
    <XStack gap="$2">
      <IconButton
        label={t`Recent commands`}
        icon={History}
        look="secondary"
        onPress={() => void pickFromAll()}
      />
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ gap: scale.space[2] }}
      >
        {suggestionsFor(commands, deviceId, typed).map((text) => (
          <Button
            key={text}
            height="$true"
            px="$3"
            maxW={widest}
            aria-label={text}
            onPress={() => onPick(text)}
          >
            <Text fontSize="$2" numberOfLines={1}>
              {text}
            </Text>
          </Button>
        ))}
      </ScrollView>
    </XStack>
  );
}
