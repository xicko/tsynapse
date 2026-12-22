import type { Device } from '@tsynapse/api';
import { Unlock } from '@tamagui/lucide-icons';
import { TextField } from '@tsynapse/ui';
import { useCallback, useState } from 'react';
import { Button, Spinner } from 'tamagui';

import { ToolCard } from './tool-card';
import { findPinProblem, useUnlock } from './unlock';
import { useOnLeave } from './use-on-leave';

export function UnlockCard({ device }: { readonly device: Device }) {
  const [pin, setPin] = useState('');
  const [mistake, setMistake] = useState<string>();
  const { unlock, unlocking, problem, forgetProblem } = useUnlock(device.id, device.displayName);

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
    <ToolCard
      title="Remote Unlock"
      icon={Unlock}
      description="Enter the PIN or password of the device. It is sent once and not kept."
    >
      <TextField
        label="PIN or password"
        error={mistake ?? problem}
        value={pin}
        onChangeText={(text) => {
          setPin(text);
          setMistake(undefined);
          forgetProblem();
        }}
        onSubmitEditing={submit}
        returnKeyType="go"
        secureTextEntry
        maxLength={64}
        autoCorrect={false}
        autoCapitalize="none"
        spellCheck={false}
        autoComplete="one-time-code"
        textContentType="oneTimeCode"
        importantForAutofill="no"
      />
      <Button
        themeInverse
        disabled={unlocking}
        aria-disabled={unlocking}
        aria-busy={unlocking}
        icon={unlocking ? <Spinner size="small" color="$color" /> : undefined}
        onPress={submit}
      >
        {unlocking ? 'Unlocking…' : 'Unlock'}
      </Button>
    </ToolCard>
  );
}
