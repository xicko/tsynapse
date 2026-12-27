import type { Terminal } from '@tsynapse/api';
import { Button, Reveal, Text } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { useChangeTmux } from './tmux-queries';

export function SizeBar({ terminal }: { readonly terminal: Terminal }) {
  const change = useChangeTmux();
  const { id: terminalId, tmux, away } = terminal;
  const fits = tmux?.fits ?? true;
  const choose = () =>
    void change
      .mutateOnce({ terminalId, fits: !fits })
      ?.catch((error: unknown) => showFailure('Could not change the size', error));
  return (
    <Reveal open={(tmux?.others ?? 0) > 0}>
      <XStack
        role="group"
        aria-label="Size of the tmux window"
        items="center"
        gap="$3"
        px="$3"
        py="$1"
        borderBottomWidth="$line.hairline"
        borderColor="$borderColor"
      >
        <Text flex={1} minW={0} fontSize="$2" color="$textMuted" numberOfLines={2}>
          {fits ? 'Another screen shows this size too.' : 'It keeps the size of another screen.'}
        </Text>
        <Button height="$true" disabled={away === true} busy={change.isPending} onPress={choose}>
          {fits ? 'Give the size back' : 'Fit to this screen'}
        </Button>
      </XStack>
    </Reveal>
  );
}
