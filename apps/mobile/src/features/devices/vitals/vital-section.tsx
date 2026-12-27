import type { Device } from '@tsynapse/api';
import { Activity } from '@tamagui/lucide-icons';
import { Text } from '@tsynapse/ui';
import { useState } from 'react';

import { useNode, useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';
import { computerTooOld } from '@/hub/needs-update';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { isComputer } from '../device-facts';
import { FactFold, FactSection } from '../fact-section';
import type { Period } from '../history/periods';
import { useIsOwn } from '../history/use-is-own';
import { LargestPrograms } from '../running/largest-programs';

import { VitalChart } from './vital-chart';
import { wasMeasured, type VitalPart } from './vital-line';
import { isHidden, isTooOld, useVitalHistory, useVitals } from './vital-queries';
import { VitalRow, VitalWords } from './vital-row';
import { notAvailable, runsFor, wordsOf } from './vital-words';

const rows = [
  { part: 'processor', label: 'Processor' },
  { part: 'memory', label: 'Memory' },
  { part: 'temperature', label: 'Temperature' },
  { part: 'network', label: 'Network' },
] as const satisfies readonly { readonly part: VitalPart; readonly label: string }[];

const now = 'Now and the last hour';
const before = 'The last 7 days';

type DeviceProps = { readonly device: Device };
type VitalsProps = DeviceProps & { readonly isConnected: boolean };

function Vitals({ device, isConnected }: VitalsProps) {
  const deviceId = device.id;
  const { data: vitals, error } = useVitals(deviceId, isConnected);
  const { data: history, error: problem } = useVitalHistory(
    deviceId,
    isConnected ? 'hour' : 'week',
  );
  const [open, setOpen] = useState<VitalPart>();
  const [period, setPeriod] = useState<Period>(isConnected ? 'day' : 'week');
  const allowsTerminals = useNode(deviceId)?.capabilities.includes('terminal');
  const title = isConnected ? now : before;
  if (isHidden(error) || isHidden(problem)) return null;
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
      {rows.map(({ part, label }) => {
        const words = vitals && wordsOf[part](vitals);
        if (vitals && !words && !wasMeasured(part, history)) {
          return <VitalWords key={part} label={label} value={notAvailable} isKnown={false} />;
        }
        return (
          <VitalRow
            key={part}
            label={label}
            value={words?.shown ?? (vitals ? notAvailable : '')}
            said={words?.said}
            isKnown={words !== undefined}
            line={{ part, history }}
            open={open === part}
            onToggle={(opens) => setOpen(opens ? part : undefined)}
          >
            <VitalChart
              deviceId={deviceId}
              part={part}
              label={label}
              period={period}
              onPeriod={setPeriod}
            />
          </VitalRow>
        );
      })}
      {isConnected ? (
        <VitalWords
          label="Running for"
          value={vitals ? runsFor(vitals) : ''}
          isKnown={vitals?.uptimeSeconds !== undefined}
        />
      ) : null}
      {isConnected && allowsTerminals ? (
        <FactFold head="Largest programs">
          <LargestPrograms device={device} />
        </FactFold>
      ) : null}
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
  const isOwn = useIsOwn(device);
  const isConnected = node?.connected === true;
  const { error } = useVitals(device.id, isOwn && isConnected);
  return (
    <LatePart
      isHere={node !== undefined && isOwn && !isHidden(error)}
      label={isConnected ? now : before}
      detail="Show the processor and the memory"
      icon={Activity}
      inGap="$5"
    >
      <Vitals key={String(isConnected)} device={device} isConnected={isConnected} />
    </LatePart>
  );
}
