import { Search } from '@tamagui/lucide-icons';
import type { RefObject } from 'react';
import { Input, XStack } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';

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

const asTheHead = oneOff(56, 'the line is the head of its window');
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
      borderBottomWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <Search size={scale.icon.standard} color="$textMuted" />
      <Input
        {...(field ? { ref: field as never } : {})}
        unstyled
        flex={1}
        minW={0}
        height={tall ? asTheHead : '$8'}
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
