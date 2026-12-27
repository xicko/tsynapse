import { t } from '@lingui/core/macro';
import { TriangleAlert } from '@tamagui/lucide-icons';
import { Text, WithInfo } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { explains } from '@/explained/explained-sheet';

const title = t`This is not a backup`;

export function NotABackup() {
  return (
    <XStack
      gap="$3"
      p="$4"
      rounded="$5"
      borderWidth="$line.hairline"
      borderColor="$warningBorder"
      bg="$warningSurface"
    >
      <View shrink={0}>
        <TriangleAlert size="$icon.standard" color="$warningText" />
      </View>
      <YStack flex={1} minW={0} gap="$1">
        <WithInfo label={title} onInfo={explains('folders')}>
          <Text role="heading" fontSize="$3" fontWeight="600">
            {title}
          </Text>
        </WithInfo>
        <Text fontSize="$2">{t`A deletion on one computer deletes the file on all.`}</Text>
      </YStack>
    </XStack>
  );
}
