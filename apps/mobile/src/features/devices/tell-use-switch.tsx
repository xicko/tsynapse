import type { Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { tsynapseNative, type BackgroundServices, type PhoneUse } from 'tsynapse-native';

import { useOccasionalServiceState } from '@/features/services/service-state';

import { inUseNow } from './device-facts';

type TellingProps = { readonly use: PhoneUse; readonly services: BackgroundServices };

function TellingSwitch({ use, services }: TellingProps) {
  const [tells, setTells] = useState(use.tells);
  const { data: state } = useOccasionalServiceState(services);
  const onlyInFront = state?.mirrorAllowed === false;
  const change = (enabled: boolean) => {
    use.tell(enabled);
    setTells(use.tells());
  };
  const counts = onlyInFront ? 'this app is open' : 'it is unlocked';
  return (
    <Group>
      <SwitchRow
        label="Show when in use"
        icon="inUse"
        hint={tells ? `“${inUseNow}” shows while ${counts}` : undefined}
        value={tells}
        onChange={change}
      />
    </Group>
  );
}

export function TellUseSwitch({ device }: { readonly device: Device }) {
  const { use, services } = tsynapseNative;
  return device.current && use && services ? <TellingSwitch use={use} services={services} /> : null;
}
