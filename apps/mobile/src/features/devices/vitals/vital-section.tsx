import type { Device } from '@tsynapse/api';
import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';

import { useDevices } from '../devices-queries';
import { FactSection } from '../fact-section';
import type { VitalPart } from './vital-line';
import { isHidden, isTooOld, useVitalHistory, useVitals } from './vital-queries';
import { VitalRow } from './vital-row';
import { notAvailable, runsFor, wordsOf } from './vital-words';

const rows = [
  { part: 'processor', label: 'Processor' },
  { part: 'memory', label: 'Memory' },
  { part: 'temperature', label: 'Temperature' },
  { part: 'network', label: 'Network', lines: 2 },
] as const satisfies readonly {
  readonly part: VitalPart;
  readonly label: string;
  readonly lines?: number;
}[];

const title = 'Now and the last hour';

type DeviceProps = { readonly device: Device };

function Vitals({ device: { id } }: DeviceProps) {
  const { data: vitals, error } = useVitals(id);
  const { data: history } = useVitalHistory(id);
  if (isHidden(error)) return null;
  if (isTooOld(error)) {
    return (
      <FactSection title={title}>
        <Text fontSize="$3" color="$textMuted">
          tsynapse on this computer is too old to measure this.
        </Text>
      </FactSection>
    );
  }
  return (
    <FactSection title={title}>
      {rows.map(({ part, label, ...more }) => {
        const words = vitals && wordsOf[part](vitals);
        const value = words?.shown ?? (vitals ? notAvailable : '');
        return (
          <VitalRow
            key={part}
            label={label}
            value={value}
            said={words?.said}
            isKnown={words !== undefined}
            line={{ part, history }}
            {...more}
          />
        );
      })}
      <VitalRow
        label="Running for"
        value={vitals ? runsFor(vitals) : ''}
        isKnown={vitals?.uptimeSeconds !== undefined}
      />
      {error && !vitals ? (
        <Text fontSize="$2" color="$dangerText">
          {failureMessage(error)}
        </Text>
      ) : null}
    </FactSection>
  );
}

export function VitalSection({ device }: DeviceProps) {
  const node = useNodes().data?.find(({ id }) => id === device.id);
  const own = useDevices().data?.find(({ current }) => current)?.ownerLogin;
  const isOfSomebodyElse = own && device.ownerLogin && device.ownerLogin !== own;
  return node?.connected && !isOfSomebodyElse ? <Vitals device={device} /> : null;
}
