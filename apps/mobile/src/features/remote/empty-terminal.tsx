import { Button, Section } from '@tsynapse/ui';
import { Radio } from '@tamagui/lucide-icons';
import { Text, XStack, YStack } from 'tamagui';

import { liveCommands, starterCommands, type StarterCommand } from './command-kinds';

type EmptyTerminalProps = {
  readonly starting: boolean;
  readonly onPick: (text: string) => void;
  readonly onLive: (words: readonly string[]) => void;
};

function Starter({ title, text, onPick }: StarterCommand & Pick<EmptyTerminalProps, 'onPick'>) {
  return (
    <Button height={44} px="$3" aria-label={`${title}: ${text}`} onPress={() => onPick(text)}>
      {title}
    </Button>
  );
}

export function EmptyTerminal({ starting, onPick, onLive }: EmptyTerminalProps) {
  return (
    <YStack flex={1} justify="center" gap="$5" py="$4">
      <Section label="Useful commands">
        <Text px="$1" fontSize="$2" color="$textMuted">
          A tap fills the field below. Nothing runs before you send it.
        </Text>
        <XStack flexWrap="wrap" gap="$2">
          {starterCommands.map((starter) => (
            <Starter key={starter.title} {...starter} onPick={onPick} />
          ))}
        </XStack>
      </Section>
      <Section label="Live, until you close it">
        <XStack flexWrap="wrap" gap="$2">
          {liveCommands.map(({ title, words }) => (
            <Button
              key={title}
              height={44}
              px="$3"
              icon={Radio}
              disabled={starting}
              onPress={() => onLive(words)}
            >
              {title}
            </Button>
          ))}
        </XStack>
      </Section>
    </YStack>
  );
}
