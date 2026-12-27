import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import { Button, endGoesBelow, Reveal, Text, textBeforeAnEnd } from '@tsynapse/ui';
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
      ?.catch((error: unknown) => showFailure(t`Could not change the size`, error));
  return (
    <Reveal open={(tmux?.others ?? 0) > 0}>
      <XStack
        {...endGoesBelow}
        role="group"
        aria-label={t`Size of the tmux window`}
        items="center"
        columnGap="$3"
        px="$3"
        py="$1"
        borderBottomWidth="$line.hairline"
        borderColor="$borderColor"
      >
        <Text {...textBeforeAnEnd()} fontSize="$2" color="$textMuted" numberOfLines={2}>
          {fits ? t`Another screen shows this size too.` : t`It keeps the size of another screen.`}
        </Text>
        <Button height="$true" disabled={away === true} busy={change.isPending} onPress={choose}>
          {fits ? t`Use the size from before` : t`Fit to this screen`}
        </Button>
      </XStack>
    </Reveal>
  );
}
