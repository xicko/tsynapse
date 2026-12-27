import type { Device } from '@tsynapse/api';
import { Activity } from '@tamagui/lucide-icons';
import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';
import { computerTooOld } from '@/hub/needs-update';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { isComputer } from '../device-facts';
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
  if (isTooOld(error)) {
    return (
      <FactSection title={title}>
        <Text fontSize="$3" color="$textMuted">
          {computerTooOld}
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
  const nodes = useNodes();
  useTellMissing(nodes, 'measurements and programs', isComputer(device));
  const node = nodes.data?.find(({ id }) => id === device.id);
  const own = useDevices().data?.find(({ current }) => current)?.ownerLogin;
  const isOfSomebodyElse = Boolean(own && device.ownerLogin && device.ownerLogin !== own);
  const isMeasured = node?.connected === true && !isOfSomebodyElse;
  const { error } = useVitals(device.id, isMeasured);
  return (
    <LatePart
      isHere={isMeasured && !isHidden(error)}
      label={title}
      detail="Show the processor and the memory"
      icon={Activity}
      inGap="$5"
    >
      <Vitals device={device} />
    </LatePart>
  );
}
