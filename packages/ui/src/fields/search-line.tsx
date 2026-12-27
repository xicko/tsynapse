import { Search } from '@tamagui/lucide-icons';
import type { RefObject } from 'react';
import { Input, XStack } from 'tamagui';

type SearchLineProps = {
  readonly label: string;
  readonly value: string;
  readonly maxLength?: number;
  readonly tall?: boolean;
  readonly listId: string;
  readonly pointedAt: string | undefined;
  readonly field?: RefObject<HTMLInputElement | null>;
  readonly onChange: (text: string) => void;
};

const withoutOutline = { outlineStyle: 'none' } as object;

export function SearchLine({
  label,
  value,
  maxLength = 200,
  tall = false,
  listId,
  pointedAt,
  field,
  onChange,
}: SearchLineProps) {
  return (
    <XStack
      shrink={0}
      items="center"
      gap="$3"
      px="$4"
      borderBottomWidth={1}
      borderColor="$borderColor"
    >
      <Search size={20} color="$textMuted" />
      <Input
        {...(field ? { ref: field as never } : {})}
        unstyled
        flex={1}
        minW={0}
        height={tall ? 56 : '$8'}
        fontFamily="$body"
        fontSize="$4"
        color="$color"
        placeholderTextColor="$textMuted"
        placeholder={label}
        role="combobox"
        aria-label={label}
        aria-expanded
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={pointedAt}
        autoCorrect={false}
        autoCapitalize="none"
        maxLength={maxLength}
        value={value}
        onChangeText={onChange}
        style={withoutOutline}
      />
    </XStack>
  );
}
