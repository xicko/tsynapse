import { t } from '@lingui/core/macro';
import { Button, endGoesBelow, Reveal, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { XStack } from 'tamagui';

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
        <XStack {...endGoesBelow} items="center" columnGap="$2" minH="$true">
          <Text
            {...textBeforeAnEnd()}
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
          {waiting ? <Button look="outline" onPress={cancel}>{t`Cancel`}</Button> : null}
        </XStack>
      ) : null}
    </Reveal>
  );
}
