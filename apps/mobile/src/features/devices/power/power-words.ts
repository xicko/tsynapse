import { t } from '@lingui/core/macro';
import type { ChangePowerInputBody, Device, Power } from '@tsynapse/api';
import type { PictureName } from '@tsynapse/ui';

export type PowerAction = ChangePowerInputBody['action'];
export type LeavingAction = NonNullable<Device['powerChange']>['action'];

export const actionNames: Readonly<Record<PowerAction, string>> = {
  sleep: t`Sleep`,
  'shut-down': t`Shut down`,
  restart: t`Restart`,
  lock: t`Lock`,
};

export const pictureOf = {
  sleep: 'sleep',
  'shut-down': 'power',
  restart: 'restart',
  lock: 'lock',
} as const satisfies Readonly<Record<PowerAction, PictureName>>;

export const anywayNames: Readonly<Record<PowerAction, string>> = {
  sleep: t`Sleep anyway`,
  'shut-down': t`Shut down anyway`,
  restart: t`Restart anyway`,
  lock: t`Lock anyway`,
};

export const leavingNames: Readonly<Record<LeavingAction, string>> = {
  sleep: t`Going to sleep…`,
  'shut-down': t`Shutting down…`,
  restart: t`Restarting…`,
};

export const failures: Readonly<Record<PowerAction, (name: string) => string>> = {
  sleep: (name) => t`${name} did not go to sleep`,
  'shut-down': (name) => t`${name} did not shut down`,
  restart: (name) => t`${name} did not restart`,
  lock: (name) => t`${name} was not locked`,
};

export const wakeHints: Readonly<Record<Power['wakeUp'], string>> = {
  likely: t`The app can wake it again`,
  unsure: t`The app may not be able to wake it`,
  'no-card': t`Nothing can wake it: no card is known`,
  'no-node': t`Nothing that is on can wake it again`,
  'turned-off': t`Waking is turned off in the settings`,
};

export const wakeWarnings: Readonly<Record<Power['wakeUp'], string | undefined>> = {
  likely: undefined,
  unsure: t`No other computer on its network is on now, so the app may not be able to wake it.`,
  'no-card': t`Its network card is not known, so nothing can wake it again.`,
  'no-node': t`No other connected computer can wake it again.`,
  'turned-off': t`Wake on LAN is turned off in the settings, so the app cannot turn it on again.`,
};
