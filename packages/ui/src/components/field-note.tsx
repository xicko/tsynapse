import { Text } from 'tamagui';

import { Problem } from './problem';
import { Reveal } from './reveal';

type FieldNoteProps = {
  readonly id?: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

export function FieldNote({ id, hint, error }: FieldNoteProps) {
  return (
    <Reveal open={Boolean(error || hint)} follows inGap="$2">
      {error ? (
        <Problem {...(id ? { id } : {})}>{error}</Problem>
      ) : (
        <Text id={id} fontSize="$2" color="$textMuted">
          {hint}
        </Text>
      )}
    </Reveal>
  );
}
