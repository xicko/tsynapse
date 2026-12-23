import { Text } from 'tamagui';

import { Reveal } from './reveal';

type FieldNoteProps = {
  readonly id?: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

export function FieldNote({ id, hint, error }: FieldNoteProps) {
  const note = error || hint;
  return (
    <Reveal open={Boolean(note)} follows inGap="$2">
      <Text
        id={id}
        role={error ? 'alert' : undefined}
        fontSize="$2"
        color={error ? '$dangerText' : '$textMuted'}
      >
        {note}
      </Text>
    </Reveal>
  );
}
