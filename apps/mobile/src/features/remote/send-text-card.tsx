import type { Device } from '@tsynapse/api';
import { Keyboard } from '@tamagui/lucide-icons';
import { Button, TextField } from '@tsynapse/ui';
import { useState } from 'react';

import { useDeviceInput } from './device-input';
import { createSecret } from './secret';
import { ToolCard } from './tool-card';

const maxLength = 1_000;
const beyondAscii = /[^\t\n\r -~]/;
const asciiHint = 'Android can only type plain English letters, digits and signs this way.';

export function SendTextCard({ device }: { readonly device: Device }) {
  const [text, setText] = useState('');
  const { send, sending } = useDeviceInput(device.id);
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
    <ToolCard
      title="Send Text"
      icon={Keyboard}
      description="Types into the field that has the focus on the device."
    >
      <TextField
        label="Text to type"
        hint={beyondAscii.test(text) ? asciiHint : undefined}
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
      <Button disabled={busy || text === ''} busy={busy} onPress={submit}>
        {busy ? 'Sending…' : 'Type'}
      </Button>
    </ToolCard>
  );
}
