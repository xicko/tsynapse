import { TriangleAlert } from '@tamagui/lucide-icons';
import { Text, View, XStack, YStack } from 'tamagui';

export function NotABackup() {
  return (
    <XStack
      gap="$3"
      p="$4"
      rounded="$5"
      borderWidth={1}
      borderColor="$warningBorder"
      bg="$warningSurface"
    >
      <View shrink={0}>
        <TriangleAlert size={20} color="$warningText" />
      </View>
      <YStack flex={1} minW={0} gap="$1">
        <Text role="heading" fontSize="$3" fontWeight="600">
          This is not a backup
        </Text>
        <Text fontSize="$2">
          When you delete a file on one computer, it is deleted on all of them. A change travels the
          same way.
        </Text>
        <Text fontSize="$2" color="$textMuted">
          What was deleted or replaced stays on the other computers for 30 days, in .stversions in
          the same folder.
        </Text>
        <Text fontSize="$2" color="$textMuted">
          Folders like .ssh and .config in it stay on their own computer. Do not keep keys or
          passwords in a synced folder.
        </Text>
      </YStack>
    </XStack>
  );
}
