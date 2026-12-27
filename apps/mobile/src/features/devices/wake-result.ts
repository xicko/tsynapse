import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

type Awaited = Pick<Device, 'displayName' | 'lastWake'>;

export type WakeResult = {
  readonly open: boolean;
  readonly failed: boolean;
  readonly text: string;
};

const missed = t`No computer that is on shares its network, so the packets may not have reached it.`;
const ignored = t`Check Wake on LAN in its BIOS and its system, and that Tailscale starts there without a login.`;

function secondsBetween(start: string, end: string): number {
  return Math.max(0, Math.round((Date.parse(end) - Date.parse(start)) / 1_000));
}

export function wakeResultOf({ displayName, lastWake }: Awaited): WakeResult | undefined {
  if (!lastWake) return undefined;
  const { startedAt, finishedAt, cameOnline, sure } = lastWake;
  if (!finishedAt) {
    const patience = t`Waiting for ${displayName} to come online. It can take up to 3 minutes.`;
    return { open: true, failed: false, text: sure ? patience : `${patience} ${missed}` };
  }
  if (cameOnline) {
    const seconds = secondsBetween(startedAt, finishedAt);
    const text = t`The last wake worked: ${displayName} was online after ${seconds} s.`;
    return { open: false, failed: false, text };
  }
  const failure = t`${displayName} did not come online within 3 minutes.`;
  return { open: false, failed: true, text: `${failure} ${sure ? ignored : missed}` };
}
