import type { Device } from '@tsynapse/api';
import { useState } from 'react';
import { Text } from 'tamagui';

import { useNode, useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';
import { computerTooOld } from '@/hub/needs-update';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { FactFold, FactSection } from '../fact-section';
import type { Period } from '../history/periods';
import { useIsOwn } from '../history/use-is-own';
import { LargestPrograms } from '../running/largest-programs';

import { VitalChart } from './vital-chart';
import type { VitalPart } from './vital-line';
import { isHidden, isTooOld, useVitalHistory, useVitals } from './vital-queries';
import { VitalRow, VitalWords } from './vital-row';
import { notAvailable, runsFor, wordsOf } from './vital-words';

const rows = [
  { part: 'processor', label: 'Processor' },
  { part: 'memory', label: 'Memory' },
  { part: 'temperature', label: 'Temperature' },
  { part: 'network', label: 'Network' },
] as const satisfies readonly { readonly part: VitalPart; readonly label: string }[];

type VitalsProps = { readonly deviceId: string; readonly isConnected: boolean };

function Vitals({ deviceId, isConnected }: VitalsProps) {
  const { data: vitals, error } = useVitals(deviceId, isConnected);
  const before = useVitalHistory(deviceId, isConnected ? 'hour' : 'week');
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
        return (
          <VitalRow
            key={part}
            label={label}
            value={words?.shown ?? (vitals ? notAvailable : '')}
            said={words?.said}
            isKnown={words !== undefined}
            line={{ part, history: before.data }}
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
          <LargestPrograms deviceId={deviceId} />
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

export function VitalSection({ device }: { readonly device: Device }) {
  const node = useNode(device.id);
  const isOwn = useIsOwn(device);
  if (!node || !isOwn) return null;
  return <Vitals key={String(node.connected)} deviceId={device.id} isConnected={node.connected} />;
}
