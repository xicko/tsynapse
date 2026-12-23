import type { Device } from '@tsynapse/api';
import { Send } from '@tamagui/lucide-icons';
import { Button, Card, useTypedText } from '@tsynapse/ui';
import { useId, useState } from 'react';
import { Input, Text, XStack } from 'tamagui';

import { useDeviceInput } from './device-input';
import { createSecret } from './secret';

const label = 'Text to type';
const maxLength = 1_000;
const beyondAscii = /[^\t\n\r -~]/;
const usualHint = 'Types into the field that has the focus on the device.';
const asciiHint = 'Android can only type plain English letters, digits and signs this way.';

export function SendTextCard({ device }: { readonly device: Device }) {
  const hintId = useId();
  const [text, setText] = useState('');
  useTypedText(text);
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
      <Text fontSize="$3" color="$textMuted">
        {label}
      </Text>
      <XStack items="center" gap="$2">
        <Input
          flex={1}
          minW={0}
          borderWidth={1}
          borderColor="$borderColor"
          aria-label={label}
          aria-describedby={hintId}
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
      <Text id={hintId} fontSize="$2" color="$textMuted">
        {beyondAscii.test(text) ? asciiHint : usualHint}
      </Text>
    </Card>
  );
}
