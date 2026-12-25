import { Button, Reveal } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import type { Waking } from './use-wake-then';

const colors = { calm: '$textMuted', hint: '$color', problem: '$dangerText' } as const;

type WakingNoteProps = {
  readonly waking: Waking;
  readonly inGap?: '$2' | '$3' | '$4';
};

export function WakingNote({ waking, inGap = '$2' }: WakingNoteProps) {
  const { note, waiting, cancel } = waking;
  return (
    <Reveal open={note !== undefined} appears follows inGap={inGap}>
      {note ? (
        <XStack items="center" gap="$2" minH={44}>
          <Text
            flex={1}
            fontSize="$2"
            color={colors[note.tone]}
            role={note.tone === 'problem' ? 'alert' : 'status'}
          >
            {note.text}
          </Text>
          {note.passed ? (
            <Text aria-hidden fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
              {note.passed}
            </Text>
          ) : null}
          {waiting ? (
            <Button look="ghost" px="$2" onPress={cancel}>
              Cancel
            </Button>
          ) : null}
        </XStack>
      ) : null}
    </Reveal>
  );
}
