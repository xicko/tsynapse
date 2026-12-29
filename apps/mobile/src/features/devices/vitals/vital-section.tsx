import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Activity } from '@tamagui/lucide-icons';
import { Text, type PictureName } from '@tsynapse/ui';
import { useState } from 'react';

import { useNode, useNodes } from '@/features/nodes/nodes-queries';
import { failureMessage } from '@/hub/failure';
import { computerTooOld } from '@/hub/needs-update';
import type { WhenItComes } from '@/queries/arrives-together';
import { LatePart } from '@/queries/late-part';
import { useTellMissing } from '@/queries/missing-parts';

import { isComputer } from '../device-facts';
import { FactFold, FactSection } from '../fact-section';
import type { Period } from '../history/periods';
import { useIsOwn } from '../history/use-is-own';
import { LargestPrograms } from '../running/largest-programs';

import { graphicsOf } from './graphics-words';
import { VitalChart } from './vital-chart';
import { wasMeasured, type VitalPart } from './vital-line';
import { isHidden, isTooOld, useVitalHistory, useVitals } from './vital-queries';
import { VitalRow, VitalWords } from './vital-row';
import { notAvailable, runsFor, wordsOf } from './vital-words';

const rows = [
  { part: 'processor', label: t`Processor`, icon: 'load' },
  { part: 'memory', label: t`Memory`, icon: 'memory' },
  { part: 'temperature', label: t`Temperature`, icon: 'heat' },
  { part: 'network', label: t`Network`, icon: 'traffic' },
] as const satisfies readonly {
  readonly part: VitalPart;
  readonly label: string;
  readonly icon: PictureName;
}[];

const lettersBesideTheLine = 20;

const now = t`Now and the last hour`;
const before = t`The last 7 days`;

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
  const graphics = vitals && graphicsOf(vitals);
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
    <FactSection title={title} letters={lettersBesideTheLine}>
      {rows.map(({ part, label, icon }) => {
        const words = vitals && wordsOf[part](vitals);
        if (vitals && !words && !wasMeasured(part, history)) {
          return (
            <VitalWords key={part} icon={icon} label={label} value={notAvailable} isKnown={false} />
          );
        }
        return (
          <VitalRow
            key={part}
            icon={icon}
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
          icon="graphics"
          label={t`Graphics`}
          value={graphics?.shown ?? (vitals ? notAvailable : '')}
          said={graphics?.said}
          isKnown={graphics !== undefined}
        />
      ) : null}
      {isConnected ? (
        <VitalWords
          icon="since"
          label={t`Running for`}
          value={vitals ? runsFor(vitals) : ''}
          isKnown={vitals?.uptimeSeconds !== undefined}
        />
      ) : null}
      {isConnected && allowsTerminals ? (
        <FactFold title={t`Largest programs`} icon="programs">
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

type VitalSectionProps = DeviceProps & { readonly onlyIf: WhenItComes };

export function VitalSection({ device, onlyIf }: VitalSectionProps) {
  const nodes = useNodes();
  useTellMissing(nodes, t`measurements and programs`, isComputer(device));
  const node = nodes.data?.find(({ id }) => id === device.id);
  const isOwn = useIsOwn(device);
  const isConnected = node?.connected === true;
  const { error } = useVitals(device.id, isOwn && isConnected);
  return (
    <LatePart
      isHere={node !== undefined && isOwn && !isHidden(error)}
      onlyIf={onlyIf}
      label={isConnected ? now : before}
      detail={t`Show the processor and the memory`}
      icon={Activity}
      inGap="$5"
    >
      <Vitals key={String(isConnected)} device={device} isConnected={isConnected} />
    </LatePart>
  );
}
