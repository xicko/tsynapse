import { t } from '@lingui/core/macro';
import type { ComputerVitals } from '@tsynapse/api';

import { percentShown } from '@/features/agents/load/load-words';
import { formatSpeed } from '@/features/files/file-facts';
import { spanUntil } from '@/time/format-time';

import type { VitalPart } from './vital-line';

const second = 1_000;
const gibibyte = 1024 ** 3;

type Words = { readonly shown: string; readonly said?: string };

export const notAvailable = t`Not available`;

function gibibytes(bytes: number): number {
  const amount = bytes / gibibyte;
  return Number(amount.toFixed(amount < 10 ? 1 : 0));
}

const wholeCelsius = (celsius: number) => `${Math.round(celsius)} °C`;

export const wordsOf: Record<VitalPart, (vitals: ComputerVitals) => Words | undefined> = {
  processor: ({ processor }) => processor && { shown: percentShown(processor.percent) },
  memory: ({ memory }) =>
    memory && {
      shown: t`${{ gibibytes: gibibytes(memory.usedBytes) }} of ${{ gibibytes2: gibibytes(memory.totalBytes) }} GB`,
    },
  temperature: ({ temperature }) => temperature && { shown: wholeCelsius(temperature.celsius) },
  network: ({ network }) => {
    if (!network) return undefined;
    const received = formatSpeed(network.receivedPerSecond);
    const sent = formatSpeed(network.sentPerSecond);
    return { shown: `↓ ${received}\n↑ ${sent}`, said: t`Receives ${received}, sends ${sent}` };
  },
};

export const formatOf: Record<VitalPart, (value: number) => string> = {
  processor: percentShown,
  memory: percentShown,
  temperature: wholeCelsius,
  network: formatSpeed,
};

export function runsFor({ uptimeSeconds }: ComputerVitals): string {
  if (uptimeSeconds === undefined) return notAvailable;
  return spanUntil(new Date(uptimeSeconds * second).toISOString(), 0);
}
