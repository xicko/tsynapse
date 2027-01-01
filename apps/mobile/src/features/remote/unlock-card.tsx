import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Unlock } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { useCallback, useState } from 'react';

import { useHub } from '@/hub/hub-session';
import { useNow } from '@/time/use-now';

import { explain, wayOutOf } from './obstacles';
import { ToolCard } from './tool-card';
import { findPinProblem, useUnlock } from './unlock';
import { useOnLeave } from './use-on-leave';

export function UnlockCard({ device }: { readonly device: Device }) {
  const [pin, setPin] = useState('');
  const [mistake, setMistake] = useState<string>();
  const { unlock, unlocking, error, forgetProblem } = useUnlock(device);

  const now = useNow();
  const { api } = useHub();
  const problem = error ? explain(error, device, now) : undefined;
  const wayOut = error ? wayOutOf(error, device, api) : undefined;

  const forget = useCallback(() => {
    setPin('');
    setMistake(undefined);
  }, []);
  useOnLeave(forget);

  const submit = () => {
    if (unlocking) return;
    const found = findPinProblem(pin);
    setMistake(found);
    if (found !== undefined) return;
    setPin('');
    unlock(pin);
  };

  return (
    <ToolCard title={t`Remote unlock`} icon={Unlock} description={t`It is sent once and not kept.`}>
      <SecretField
        label={t`PIN or password`}
        error={mistake ?? problem}
        value={pin}
        onChangeText={(text) => {
          setPin(text);
          setMistake(undefined);
          forgetProblem();
        }}
        onSubmitEditing={submit}
        returnKeyType="go"
        maxLength={64}
        autoComplete="one-time-code"
        textContentType="oneTimeCode"
        importantForAutofill="no"
      />
      {wayOut ? (
        <Button look="outline" onPress={wayOut.onPress}>
          {wayOut.label}
        </Button>
      ) : null}
      <Button look="primary" busy={unlocking} onPress={submit}>
        {unlocking ? t`Unlocking…` : t`Unlock`}
      </Button>
    </ToolCard>
  );
}
