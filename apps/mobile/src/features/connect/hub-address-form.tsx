import { TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { Button, Spinner, YStack } from 'tamagui';

import { useHubCheck } from './use-hub-check';

type HubAddressFormProps = {
  readonly submitLabel: string;
  readonly onConnected: (hubUrl: string) => void;
};

export function HubAddressForm({ submitLabel, onConnected }: HubAddressFormProps) {
  const [input, setInput] = useState('');
  const { checking, problem, check, cancel } = useHubCheck();

  const submit = async () => {
    const hubUrl = await check(input);
    if (hubUrl !== undefined) onConnected(hubUrl);
  };

  return (
    <YStack gap="$4">
      <TextField
        label="Hub address"
        placeholder="http://hub:7420"
        hint="The Tailscale name or address of the computer that runs the hub."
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
      <Button
        themeInverse
        disabled={checking}
        aria-disabled={checking}
        aria-busy={checking}
        icon={checking ? <Spinner color="$color" /> : undefined}
        onPress={() => void submit()}
      >
        {checking ? 'Checking…' : submitLabel}
      </Button>
    </YStack>
  );
}
