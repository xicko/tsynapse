import { KeyRound } from '@tamagui/lucide-icons';
import { Group, Row, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { Text } from 'tamagui';
import type { CodesResult } from 'tsynapse-native';

import { CopyRow } from '@/features/devices/copy-button';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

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
    <>
      <Hint>
        Android hides messages with a one-time code from apps like this one, so the hub gets only
        their sender.
      </Hint>
      {state.rootCanShowCodes ? null : (
        <>
          <Hint>Run this once on a computer that is connected over ADB:</Hint>
          <Text px="$4" fontSize="$2" select="text">
            {command}
          </Text>
        </>
      )}
      <Group>
        {state.rootCanShowCodes ? (
          <Row
            title={asking ? 'Asking for root…' : 'Allow one-time codes with root'}
            icon={KeyRound}
            busy={asking}
            onPress={() => void show()}
          />
        ) : (
          <CopyRow label="Copy command" text={command} />
        )}
      </Group>
    </>
  );
}
