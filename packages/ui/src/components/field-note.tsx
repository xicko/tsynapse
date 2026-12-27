import type { TamaguiTextElement } from 'tamagui';

import { useNoteOfField } from '../sheets/wrong-fields';
import { Problem } from './problem';
import { Reveal } from './reveal';
import { Text } from './text';

type FieldNoteProps = {
  readonly id?: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

export function FieldNote({ id, hint, error }: FieldNoteProps) {
  const note = useNoteOfField<TamaguiTextElement>(Boolean(error));
  return (
    <Reveal open={Boolean(error || hint)} follows inGap="$2">
      {error ? (
        <Problem ref={note} {...(id ? { id } : {})}>
          {error}
        </Problem>
      ) : (
        <Text id={id} fontSize="$2" color="$textMuted">
          {hint}
        </Text>
      )}
    </Reveal>
  );
}
