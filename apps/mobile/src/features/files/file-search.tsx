import { Button } from '@tsynapse/ui';
import { Search, X } from '@tamagui/lucide-icons';
import { Input, View, XStack } from 'tamagui';

type FileSearchProps = {
  readonly value: string;
  readonly onChange: (text: string) => void;
};

export function FileSearch({ value, onChange }: FileSearchProps) {
  return (
    <XStack items="center">
      <Input
        flex={1}
        minW={0}
        pl={40}
        pr={48}
        borderWidth={1}
        borderColor="$borderColor"
        aria-label="Search files"
        placeholder="Search files"
        value={value}
        maxLength={200}
        autoCapitalize="none"
        autoCorrect={false}
        enterKeyHint="search"
        onChangeText={onChange}
      />
      <View position="absolute" l={12} pointerEvents="none">
        <Search size={18} color="$textMuted" />
      </View>
      {value ? (
        <Button
          look="ghost"
          position="absolute"
          r={0}
          width={44}
          p={0}
          icon={X}
          aria-label="Clear the search"
          onPress={() => onChange('')}
        />
      ) : null}
    </XStack>
  );
}
