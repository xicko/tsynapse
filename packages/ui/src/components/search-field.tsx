import { Search, X } from '@tamagui/lucide-icons';
import { Input, View, XStack } from 'tamagui';

import { Button } from './button';
import { FadeIn } from './fade-in';

type SearchFieldProps = {
  readonly label: string;
  readonly value: string;
  readonly maxLength?: number;
  readonly autoFocus?: boolean;
  readonly onChange: (text: string) => void;
};

export function SearchField({
  label,
  value,
  maxLength = 200,
  autoFocus = false,
  onChange,
}: SearchFieldProps) {
  return (
    <XStack flex={1} minW={0} items="center">
      <Input
        flex={1}
        minW={0}
        height={44}
        pl={42}
        pr={44}
        borderWidth={1}
        borderColor="$borderColor"
        role="searchbox"
        aria-label={label}
        placeholder={label}
        value={value}
        maxLength={maxLength}
        autoFocus={autoFocus}
        onChangeText={onChange}
        returnKeyType="search"
        autoCorrect={false}
        autoCapitalize="none"
      />
      <View position="absolute" l={14} pointerEvents="none">
        <Search size={18} color="$textMuted" />
      </View>
      {value ? (
        <View position="absolute" r={0}>
          <FadeIn>
            <Button
              look="ghost"
              width={44}
              height={44}
              p={0}
              aria-label="Clear the search"
              icon={X}
              onPress={() => onChange('')}
            />
          </FadeIn>
        </View>
      ) : null}
    </XStack>
  );
}
