import type { Device } from '@tsynapse/api';
import { Send } from '@tamagui/lucide-icons';
import { Button, Card, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { View, XStack } from 'tamagui';

import { useDeviceInput } from './device-input';
import { createSecret } from './secret';

const maxLength = 1_000;
const beyondAscii = /[^\t\n\r -~]/;
const usualHint = 'Types into the field that has the focus on the device.';
const asciiHint = 'Android can only type plain English letters, digits and signs this way.';

export function SendTextCard({ device }: { readonly device: Device }) {
  const [text, setText] = useState('');
  const { send, sending } = useDeviceInput(device);
  const busy = sending > 0;

  const submit = () => {
    if (busy || text === '') return;
    const secret = createSecret(text);
    send(
      () => ({ kind: 'text', text: secret.take() }),
      () => setText((current) => (current === text ? '' : current)),
    );
  };

  return (
    <Card>
      <XStack items="center" gap="$2">
        <View flex={1} minW={0}>
          <TextField
            label="Text to type"
            hint={beyondAscii.test(text) ? asciiHint : usualHint}
            value={text}
            onChangeText={setText}
            onSubmitEditing={submit}
            submitBehavior="submit"
            returnKeyType="send"
            maxLength={maxLength}
            autoCorrect={false}
            autoComplete="off"
            autoCapitalize="none"
          />
        </View>
        <Button
          look="primary"
          height={44}
          px="$3"
          icon={Send}
          aria-label="Send text"
          disabled={busy || text === ''}
          busy={busy}
          onPress={submit}
        >
          Send
        </Button>
      </XStack>
    </Card>
  );
}
