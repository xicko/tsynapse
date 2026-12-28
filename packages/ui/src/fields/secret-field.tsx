import { t } from '@lingui/core/macro';
import { Eye, EyeOff } from '@tamagui/lucide-icons';
import { useState, type ComponentProps } from 'react';
import { Platform } from 'react-native';

import { BoxedInput } from '../components/boxed-input';
import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { IconButton } from '../components/icon-button';
import { useTypedText } from '../components/typed-texts';

type SecretFieldProps = Omit<
  ComponentProps<typeof BoxedInput>,
  'after' | 'aria-label' | 'id' | 'multiline' | 'secureTextEntry' | 'shrinks' | 'value' | 'wrong'
> &
  FieldWords & { readonly value: string };

const learnsNothing =
  Platform.OS === 'android' ? ({ keyboardType: 'visible-password' } as const) : {};

export function SecretField({
  label,
  hint,
  error,
  disabled = false,
  value,
  ...input
}: SecretFieldProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const [shown, setShown] = useState(false);
  const held = useTypedText(value);
  if (shown && value === '') setShown(false);
  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <BoxedInput
        autoCorrect={false}
        autoCapitalize="none"
        spellCheck={false}
        {...(shown ? learnsNothing : {})}
        {...input}
        {...held}
        {...said}
        secureTextEntry={!shown}
        wrong={error !== undefined}
        value={value}
        disabled={disabled}
        after={
          <IconButton
            label={shown ? t`Hide what is typed` : t`Show what is typed`}
            icon={shown ? EyeOff : Eye}
            iconColor="$textMuted"
            disabled={disabled || value === ''}
            onPress={() => setShown(!shown)}
          />
        }
      />
    </FieldFrame>
  );
}
