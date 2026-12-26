import type { ComputerVitals } from '@tsynapse/api';

import { memoryShown, percentShown } from '@/features/agents/load/load-words';
import { formatSpeed } from '@/features/files/file-facts';
import { spanUntil } from '@/time/format-time';

import type { VitalPart } from './vital-line';

const second = 1_000;

type Words = { readonly shown: string; readonly said?: string };

export const notAvailable = 'Not available';

export const wordsOf: Record<VitalPart, (vitals: ComputerVitals) => Words | undefined> = {
  processor: ({ processor }) => processor && { shown: percentShown(processor.percent) },
  memory: ({ memory }) =>
    memory && { shown: `${memoryShown(memory.usedBytes)} of ${memoryShown(memory.totalBytes)}` },
  temperature: ({ temperature }) =>
    temperature && { shown: `${Math.round(temperature.celsius)} °C` },
  network: ({ network }) => {
    if (!network) return undefined;
    const received = formatSpeed(network.receivedPerSecond);
    const sent = formatSpeed(network.sentPerSecond);
    return { shown: `↓ ${received}\n↑ ${sent}`, said: `Receives ${received}, sends ${sent}` };
  },
};

export function runsFor({ uptimeSeconds }: ComputerVitals): string {
  if (uptimeSeconds === undefined) return notAvailable;
  return spanUntil(new Date(uptimeSeconds * second).toISOString(), 0);
}
