import { t } from '@lingui/core/macro';
import { codeFont, Text } from '@tsynapse/ui';
import { View, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { sentence } from '@/sentences/sentence';

import type { ServerCheck } from './provider';
import { choosesEncryption, type ServerKind } from './server-draft';
import { wordOfState } from './troubles';

type ServerKeyProps = { readonly check: ServerCheck; readonly server: ServerKind };

export function ServerKey({ check, server }: ServerKeyProps) {
  const { state, reason, fingerprint } = check;
  const why = reason ? sentence(reason) : undefined;
  return (
    <YStack gap="$4">
      {state === 'changed_key' ? (
        <Notice tone="error" title={wordOfState.changed_key} message={why} />
      ) : (
        <Text>{why}</Text>
      )}
      <YStack gap="$2">
        <Text fontSize="$2" color="$textMuted">
          {choosesEncryption(server)
            ? t`The certificate that the server shows`
            : t`The key that the server shows`}
        </Text>
        <View p="$3" rounded="$4" bg="$field">
          <Text select="text" fontSize="$2" wordWrap="break-word" style={{ fontFamily: codeFont }}>
            {fingerprint}
          </Text>
        </View>
      </YStack>
    </YStack>
  );
}
