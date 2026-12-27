import { t } from '@lingui/core/macro';
import { Button, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import type { SaveHubUrl } from '@/hub/hub-store';

import { useHubCheck } from './use-hub-check';

type HubAddressFormProps = {
  readonly submitLabel: string;
  readonly onConnected: SaveHubUrl;
};

export function HubAddressForm({ submitLabel, onConnected }: HubAddressFormProps) {
  const [input, setInput] = useState('');
  const { checking, problem, check, cancel } = useHubCheck();

  const submit = async () => {
    const checked = await check(input);
    if (checked) onConnected(checked.hubUrl, checked.hubId);
  };

  return (
    <YStack gap="$4">
      <TextField
        label={t`Hub address`}
        placeholder="http://hub:7420"
        hint={t`Its Tailscale name or address`}
        error={problem}
        value={input}
        onChangeText={(text) => {
          setInput(text);
          cancel();
        }}
        onSubmitEditing={() => void submit()}
        inputMode="url"
        returnKeyType="go"
        autoCorrect={false}
        autoComplete="off"
        autoCapitalize="none"
      />
      <Button look="primary" busy={checking} onPress={() => void submit()}>
        {checking ? t`Checking…` : submitLabel}
      </Button>
    </YStack>
  );
}
