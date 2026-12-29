import { t } from '@lingui/core/macro';
import { Fingerprint } from '@tamagui/lucide-icons';
import { Button, Text } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { QueryView } from '@/queries/query-view';

import { useCreateKey, useOwnerKey } from './owner-key-queries';

export type PhoneKey = { readonly publicKey: string; readonly code: string };

function CreateKey({ isInvalid }: { readonly isInvalid: boolean }) {
  const { mutate, isPending, error } = useCreateKey();
  return (
    <YStack gap="$4">
      <Text>
        {isInvalid
          ? t`The fingerprints of this phone were changed, so its key no longer counts.`
          : t`This needs a key that never leaves this phone. Each use of it asks for your fingerprint.`}
      </Text>
      <Failure what={t`Create the key`} error={error} />
      <Button look="primary" icon={Fingerprint} busy={isPending} onPress={() => mutate()}>
        {isInvalid ? t`Create a new key` : t`Create the key`}
      </Button>
    </YStack>
  );
}

type WithOwnerKeyProps = { readonly children: (key: PhoneKey) => ReactNode };

export function WithOwnerKey({ children }: WithOwnerKeyProps) {
  return (
    <QueryView
      query={useOwnerKey()}
      loading={t`Looking for the key…`}
      failed={t`Could not read the key`}
      fits="content"
    >
      {(key) => {
        if (key?.state === 'there' && key.publicKey && key.code) {
          return children({ publicKey: key.publicKey, code: key.code });
        }
        if (key?.state === 'no-fingerprint') {
          return <Text>{t`Set up a fingerprint or face on this device first.`}</Text>;
        }
        if (key?.state === 'missing' || key?.state === 'invalid') {
          return <CreateKey isInvalid={key.state === 'invalid'} />;
        }
        return <Text>{t`This needs Android 12 and a phone that keeps keys in its hardware.`}</Text>;
      }}
    </QueryView>
  );
}
