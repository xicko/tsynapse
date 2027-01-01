import { t } from '@lingui/core/macro';
import { Search, X } from '@tamagui/lucide-icons';
import { Platform, type TextInputProps } from 'react-native';
import { Spinner, View } from 'tamagui';

import { faded } from '../theme/faded';
import { scale } from '../theme/scale';
import { BoxedInput } from './boxed-input';
import { FadeIn } from './fade-in';
import { IconButton } from './icon-button';

type ListBelow = {
  readonly id: string;
  readonly pointedAt: string | undefined;
  readonly onKeyPress: NonNullable<TextInputProps['onKeyPress']>;
};

type SearchFieldProps = {
  readonly label: string;
  readonly value: string;
  readonly maxLength?: number;
  readonly autoFocus?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly floats?: boolean;
  readonly list?: ListBelow;
  readonly onChange: (text: string) => void;
  readonly onSubmit?: () => void;
};

const iconSize = scale.icon.standard;

function asCombobox({ id, pointedAt, onKeyPress }: ListBelow): object {
  if (Platform.OS !== 'web') return {};
  const opened = pointedAt === undefined ? {} : { 'aria-controls': id };
  return {
    role: 'combobox',
    'aria-autocomplete': 'list',
    'aria-expanded': pointedAt !== undefined,
    'aria-activedescendant': pointedAt,
    ...opened,
    onKeyPress,
  };
}

export function SearchField({
  label,
  value,
  maxLength = 200,
  autoFocus = false,
  busy = false,
  disabled = false,
  floats = false,
  list,
  onChange,
  onSubmit,
}: SearchFieldProps) {
  return (
    <View grow={1} shrink={1} minW={0} opacity={disabled ? faded.off : 1}>
      <BoxedInput
        role="searchbox"
        floats={floats}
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
        {...(onSubmit ? { onSubmitEditing: onSubmit } : {})}
        autoCorrect={false}
        autoCapitalize="none"
        px="$2.5"
        {...(list ? asCombobox(list) : {})}
        before={
          <View
            width={iconSize}
            height={iconSize}
            marginInlineStart="$3"
            justify="center"
            pointerEvents="none"
          >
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
              <IconButton label={t`Clear the search`} icon={X} onPress={() => onChange('')} />
            </FadeIn>
          ) : null
        }
      />
    </View>
  );
}
