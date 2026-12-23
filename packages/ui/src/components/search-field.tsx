import { Search, X } from '@tamagui/lucide-icons';
import { Input, View, XStack } from 'tamagui';

import { Button } from './button';

type SearchFieldProps = {
  readonly label: string;
  readonly value: string;
  readonly maxLength?: number;
  readonly onChange: (text: string) => void;
};

export function SearchField({ label, value, maxLength = 200, onChange }: SearchFieldProps) {
  return (
    <XStack flex={1} minW={0} items="center">
      <Input
        flex={1}
        minW={0}
        height={44}
        pl={42}
        pr={value ? 44 : '$3'}
        borderWidth={1}
        borderColor="$borderColor"
        role="searchbox"
        aria-label={label}
        placeholder={label}
        value={value}
        maxLength={maxLength}
        onChangeText={onChange}
        returnKeyType="search"
        autoCorrect={false}
        autoCapitalize="none"
      />
      <View position="absolute" l={14} pointerEvents="none">
        <Search size={18} color="$textMuted" />
      </View>
      {value ? (
        <Button
          look="ghost"
          position="absolute"
          r={0}
          width={44}
          height={44}
          p={0}
          aria-label="Clear the search"
          icon={X}
          onPress={() => onChange('')}
        />
      ) : null}
    </XStack>
  );
}
