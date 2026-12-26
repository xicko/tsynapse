import { Search, X } from '@tamagui/lucide-icons';
import { Spinner, View } from 'tamagui';

import { faded } from '../theme/faded';
import { scale } from '../theme/scale';
import { BoxedInput } from './boxed-input';
import { FadeIn } from './fade-in';
import { IconButton } from './icon-button';

type SearchFieldProps = {
  readonly label: string;
  readonly value: string;
  readonly maxLength?: number;
  readonly autoFocus?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (text: string) => void;
};

const iconSize = scale.icon.standard;

export function SearchField({
  label,
  value,
  maxLength = 200,
  autoFocus = false,
  busy = false,
  disabled = false,
  onChange,
}: SearchFieldProps) {
  return (
    <View flex={1} minW={0} opacity={disabled ? faded.off : 1}>
      <BoxedInput
        role="searchbox"
        aria-label={label}
        aria-busy={busy}
        aria-disabled={disabled}
        placeholder={label}
        value={value}
        maxLength={maxLength}
        autoFocus={autoFocus}
        disabled={disabled}
        onChangeText={onChange}
        returnKeyType="search"
        autoCorrect={false}
        autoCapitalize="none"
        px="$2.5"
        before={
          <View width={iconSize} height={iconSize} ml="$3" justify="center" pointerEvents="none">
            {busy ? (
              <FadeIn>
                <Spinner aria-hidden size="small" color="$textMuted" />
              </FadeIn>
            ) : (
              <Search size={iconSize} color="$textMuted" />
            )}
          </View>
        }
        after={
          value && !disabled ? (
            <FadeIn>
              <IconButton label="Clear the search" icon={X} onPress={() => onChange('')} />
            </FadeIn>
          ) : null
        }
      />
    </View>
  );
}
