import { t } from '@lingui/core/macro';
import { FileUp, FolderUp } from '@tamagui/lucide-icons';
import { Button, SmoothHeight } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

type ChooseButtonsProps = {
  readonly opening: boolean;
  readonly small: boolean;
  readonly onPress: () => void;
  readonly onFolder: (() => void) | undefined;
};

export function ChooseButtons({ opening, small, onPress, onFolder }: ChooseButtonsProps) {
  const hint = Platform.OS === 'web' ? t`Choose files or drop them here` : t`Choose files`;
  return (
    <SmoothHeight>
      <YStack gap="$2">
        <Button
          height={small ? undefined : '$12'}
          borderWidth="$line.hairline"
          borderStyle="dashed"
          borderColor="$borderStrong"
          bg="$surface"
          flexDirection={small ? 'row' : 'column'}
          icon={<FileUp color="$textMuted" />}
          busy={opening}
          onPress={onPress}
        >
          {opening ? t`Opening…` : small ? t`Choose more files` : hint}
        </Button>
        {onFolder ? (
          <Button
            look="outline"
            icon={<FolderUp color="$textMuted" />}
            onPress={onFolder}
          >{t`Choose a folder`}</Button>
        ) : null}
      </YStack>
    </SmoothHeight>
  );
}
