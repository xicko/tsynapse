import { t } from '@lingui/core/macro';
import type { Api, Device } from '@tsynapse/api';
import { ApiError } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { router } from 'expo-router';
import { tsynapseNative } from 'tsynapse-native';

import { failureMessage } from '@/hub/failure';
import type { failureLook } from '@/hub/show-failure';
import { openOnTab } from '@/navigation/places';
import { sentence } from '@/sentences/sentence';
import { openSheet } from '@/sheets/open-sheet';
import { sinceTime } from '@/time/format-time';

import type { HelpTopic } from './adb-help-sheet';
import { openDebugging } from './ask-for-debugging';

const prefix = 'urn:tsynapse:adb:';

const neverReachedThePhone = new Set([
  'no-port',
  'unconfirmed-port',
  'no-computer',
  'offline',
  'refused',
  'wireless-debugging-off',
  'silent',
  'unpaired',
  'not-allowed',
  'not-ready',
]);

export type WayOut = {
  readonly label: string;
  readonly shortLabel?: string;
  readonly onPress: () => void;
};

type FailureLook = ReturnType<typeof failureLook>;
type Reached = Pick<Device, 'id' | 'displayName' | 'current' | 'online' | 'lastSeenAt'>;

export function kindOf(error: unknown): string | undefined {
  const type = error instanceof ApiError ? error.problem?.type : undefined;
  return type?.startsWith(prefix) ? type.slice(prefix.length) : undefined;
}

export function isObstacle(error: unknown): boolean {
  const kind = kindOf(error);
  return kind !== undefined && neverReachedThePhone.has(kind);
}

export function offlineSince({ lastSeenAt }: Pick<Device, 'lastSeenAt'>, now: number): string {
  return lastSeenAt
    ? t`Offline since ${{ since: sinceTime(lastSeenAt, now) }}.`
    : t`This phone is offline.`;
}

export function explain(error: unknown, device: Reached, now: number): string {
  if (kindOf(error) === 'offline' && !device.online) return offlineSince(device, now);
  return kindOf(error) === undefined ? failureMessage(error) : sentence(failureMessage(error));
}

async function showHelp(deviceId: string, topic: HelpTopic, retry: (() => void) | undefined) {
  const answer = await openSheet('adb-help-sheet', { deviceId, topic });
  if (answer === 'done') retry?.();
}

function openPort({ id, current }: Reached, topic: HelpTopic, retry: (() => void) | undefined) {
  if (current && tsynapseNative.wirelessAdb) router.push('/services');
  else void showHelp(id, topic, retry);
}

function pairPhone({ id, current }: Reached, retry: (() => void) | undefined) {
  if (current && tsynapseNative.pairing?.isSupported()) router.push('/services');
  else void openSheet('adb-pair-sheet', { deviceId: id, onPaired: retry });
}

const opensHere = ({ current }: Reached) =>
  current && tsynapseNative.pairing?.isSupported() === true;

export const toDevices: WayOut = {
  label: t`Devices`,
  onPress: () => openOnTab('/devices'),
};

export function wayOutOf(
  error: unknown,
  device: Reached,
  api: Api,
  retry?: () => void,
): WayOut | undefined {
  switch (kindOf(error)) {
    case 'refused':
      return { label: t`How to open it`, onPress: () => openPort(device, 'closed', retry) };
    case 'wireless-debugging-off':
      return {
        label: opensHere(device) ? t`Open Wireless debugging` : t`Open it on the phone`,
        shortLabel: t`Open it`,
        onPress: () => openDebugging(api, device),
      };
    case 'silent':
      return {
        label: t`Open and close the port once in the app`,
        shortLabel: t`How to fix it`,
        onPress: () => openPort(device, 'silent', retry),
      };
    case 'unpaired':
      return {
        label: t`Pair it`,
        onPress: () => pairPhone(device, retry),
      };
    case 'no-port':
    case 'unconfirmed-port':
      return {
        label: t`Set the ADB port`,
        onPress: () => void openSheet('adb-port-sheet', { deviceId: device.id }),
      };
    case 'no-computer':
    case 'older-node':
      return toDevices;
    case undefined:
    default:
      return retry && { label: t`Try again`, onPress: retry };
  }
}

export function showObstacle(
  look: FailureLook,
  error: unknown,
  device: Reached,
  api: Api,
  more?: string,
): void {
  const wayOut = wayOutOf(error, device, api);
  const action = wayOut && { ...wayOut, label: wayOut.shortLabel ?? wayOut.label };
  const message = [explain(error, device, Date.now()), more].filter(Boolean).join(' ');
  showToast({ ...look, message, ...(action ? { action } : {}) });
}
