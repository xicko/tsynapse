import type { ChangePowerInputBody, Device, Power } from '@tsynapse/api';
import type { PictureName } from '@tsynapse/ui';

export type PowerAction = ChangePowerInputBody['action'];
export type LeavingAction = NonNullable<Device['powerChange']>['action'];

export const actionNames: Readonly<Record<PowerAction, string>> = {
  sleep: 'Sleep',
  'shut-down': 'Shut down',
  restart: 'Restart',
  lock: 'Lock',
};

export const pictureOf = {
  sleep: 'sleep',
  'shut-down': 'power',
  restart: 'restart',
  lock: 'lock',
} as const satisfies Readonly<Record<PowerAction, PictureName>>;

export const leavingNames: Readonly<Record<LeavingAction, string>> = {
  sleep: 'Going to sleep…',
  'shut-down': 'Shutting down…',
  restart: 'Restarting…',
};

export const failures: Readonly<Record<PowerAction, string>> = {
  sleep: 'did not go to sleep',
  'shut-down': 'did not shut down',
  restart: 'did not restart',
  lock: 'was not locked',
};

export const wakeHints: Readonly<Record<Power['wakeUp'], string>> = {
  likely: 'The app can wake it again',
  unsure: 'The app may not be able to wake it',
  'no-card': 'Nothing can wake it: no card is known',
  'no-node': 'Nothing that is on can wake it again',
  'turned-off': 'Waking is turned off in the settings',
};

export const wakeWarnings: Readonly<Record<Power['wakeUp'], string | undefined>> = {
  likely: undefined,
  unsure: 'No other computer on its network is on now, so the app may not be able to wake it.',
  'no-card': 'Its network card is not known, so nothing can wake it again.',
  'no-node': 'No other connected computer can wake it again.',
  'turned-off': 'Wake on LAN is turned off in the settings, so the app cannot turn it on again.',
};
