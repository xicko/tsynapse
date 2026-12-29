import { t } from '@lingui/core/macro';
import { codeStyle, Group, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { CopyRow } from '@/components/copy-button';

import { Hint } from './service-rows';

type CodesCommandProps = { readonly packageName: string };

export function CodesCommand({ packageName }: CodesCommandProps) {
  const command = `adb shell cmd appops set ${packageName} RECEIVE_SENSITIVE_NOTIFICATIONS allow`;
  return (
    <YStack gap="$2">
      <Hint>{t`Run this once on a computer that is connected over ADB:`}</Hint>
      <Text px="$4" fontSize="$2" select="text" style={codeStyle}>
        {command}
      </Text>
      <Group>
        <CopyRow label={t`Copy command`} text={command} />
      </Group>
      <Hint>{t`Codes still hidden after that? Restart the phone.`}</Hint>
    </YStack>
  );
}
