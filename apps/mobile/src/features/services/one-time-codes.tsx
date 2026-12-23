import { showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';
import type { CodesResult } from 'tsynapse-native';

import { CopyButton } from '@/features/devices/copy-button';

import type { ServiceSectionProps } from './permission-sections';
import { Hint, StatusRow } from './service-rows';

const failures: Record<Exclude<CodesResult, 'done'>, string> = {
  refused: 'Root was not allowed for tsynapse.',
  'no-answer': 'Root did not answer in time.',
  failed: 'Android still hides them after the change.',
};

export function OneTimeCodes({ services, state, onChanged }: ServiceSectionProps) {
  const [asking, setAsking] = useState(false);
  const command = `adb shell cmd appops set ${state.packageName} RECEIVE_SENSITIVE_NOTIFICATIONS allow`;

  const show = async () => {
    setAsking(true);
    const result = await services.showOneTimeCodes().catch((): CodesResult => 'failed');
    setAsking(false);
    onChanged();
    if (result === 'done') showToast({ title: 'One-time codes reach the hub now' });
    else showToast({ title: 'Nothing changed', message: failures[result], tone: 'error' });
  };

  return (
    <YStack pt="$2" gap="$2">
      {state.rootCanShowCodes ? (
        <StatusRow label="One-time codes" on={false} disabled={asking} onPress={() => void show()}>
          {asking ? 'Asking for root…' : 'Allow one-time codes with root'}
        </StatusRow>
      ) : null}
      <Hint>
        Android hides messages with a one-time code from apps like this one, so the hub gets only
        their sender.
      </Hint>
      {state.rootCanShowCodes ? null : (
        <>
          <Hint>Run this once on a computer that is connected over ADB:</Hint>
          <Text px="$2" fontSize="$2" select="text">
            {command}
          </Text>
          <CopyButton label="Copy command" text={command} />
        </>
      )}
    </YStack>
  );
}
