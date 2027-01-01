import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { PlainText } from '@/components/plain-text-view';

function Code({ children, label }: { readonly children: string; readonly label: string }) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted">
        {label}
      </Text>
      <PlainText code fontSize="$3" p="$3" rounded="$4" bg="$field">
        {children}
      </PlainText>
    </YStack>
  );
}

type RunCommandProps = {
  readonly command: string;
  readonly code?: string;
  readonly onDone: () => void;
};

export function RunCommand({ command, code, onDone }: RunCommandProps) {
  return (
    <YStack gap="$4">
      <Code label={t`Command`}>{command}</Code>
      {code ? <Code label={t`The command has to show this code`}>{code}</Code> : null}
      <Button
        look={code ? 'primary' : 'outline'}
        icon={Copy}
        onPress={() => void copyText(command, t`Command`)}
      >{t`Copy the command`}</Button>
      <Button onPress={onDone}>{t`I ran it`}</Button>
    </YStack>
  );
}
