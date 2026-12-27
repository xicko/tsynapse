import { t } from '@lingui/core/macro';
import { Button, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

type BarkAddressProps = {
  readonly busy: boolean;
  readonly error: Error | null;
  readonly onSubmit: (address: string) => void;
};

export function BarkAddress({ busy, error, onSubmit }: BarkAddressProps) {
  const [address, setAddress] = useState('');
  const typed = address.trim();
  const submit = () => {
    if (typed !== '' && !busy) onSubmit(typed);
  };
  return (
    <YStack gap="$3">
      <TextField
        label={t`Address from Bark`}
        placeholder="https://api.day.app/…"
        hint={t`Bark shows it on its first page. The text behind the key does not matter.`}
        error={error ? failureMessage(error) : undefined}
        value={address}
        onChangeText={setAddress}
        onSubmitEditing={submit}
        inputMode="url"
        returnKeyType="go"
        autoCorrect={false}
        autoComplete="off"
        autoCapitalize="none"
      />
      <Button look="primary" busy={busy} disabled={typed === ''} onPress={submit}>
        {t`Connect and test`}
      </Button>
    </YStack>
  );
}
