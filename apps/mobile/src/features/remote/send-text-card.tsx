import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Send } from '@tamagui/lucide-icons';
import { Button, Card } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { useState } from 'react';

import { useDeviceInput } from './device-input';
import { createSecret } from './secret';

const maxLength = 1_000;
const beyondAscii = /[^\t\n\r -~]/;
const usualHint = t`Types into the field that has the focus on the device.`;
const asciiHint = t`Android can only type plain English letters, digits and signs this way.`;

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
      <FieldWithEnd
        label={t`Text to type`}
        hint={beyondAscii.test(text) ? asciiHint : usualHint}
        value={text}
        onChangeText={setText}
        onSubmit={submit}
        returnKeyType="send"
        maxLength={maxLength}
        autoCorrect={false}
        autoComplete="off"
        autoCapitalize="none"
        end={
          <Button
            look="primary"
            icon={Send}
            aria-label={t`Send text`}
            disabled={busy || text === ''}
            busy={busy}
            onPress={submit}
          >
            {t`Send`}
          </Button>
        }
      />
    </Card>
  );
}
