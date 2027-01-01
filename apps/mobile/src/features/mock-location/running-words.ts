import { t } from '@lingui/core/macro';
import type { MockLocation } from '@tsynapse/api';

import { useDevices } from '@/features/devices/devices-queries';

export function doesWhat({ state, isPaused, points }: MockLocation, isAtEnd: boolean): string {
  if (state === 'asked') return t`Waiting for the phone…`;
  if (state === 'failed') return t`The phone did not answer`;
  if (points.length === 1) return t`Stays here`;
  if (isAtEnd) return t`Arrived`;
  return isPaused ? t`Paused` : t`On the way`;
}

export function useStarter({ startedBy }: MockLocation): string | undefined {
  const own = useDevices().data?.find(({ current }) => current)?.displayName;
  if (!startedBy || (startedBy.kind === 'device' && startedBy.name === own)) return undefined;
  return t`Started by ${startedBy.name}`;
}
