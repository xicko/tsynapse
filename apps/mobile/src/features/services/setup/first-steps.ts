import { tsynapseNative, type ServiceState } from 'tsynapse-native';

import { storage, storageKeys } from '@/storage/storage';

import { allowAccess, allowBattery, allowMessages, type Repair } from '../repairs';

export type FirstStep = {
  readonly title: string;
  readonly reason: string;
  readonly action: string;
  readonly repair: Repair;
  readonly mayBeRestricted?: boolean;
  readonly isDone: (state: ServiceState) => boolean;
};

export const firstSteps: readonly FirstStep[] = [
  {
    title: 'Show messages of your devices',
    reason: 'Files that arrive, reminders and requests of agents appear as notifications.',
    action: 'Allow notifications',
    repair: allowMessages,
    isDone: (state) => state.notificationsAllowed,
  },
  {
    title: 'Send the notifications of this phone',
    reason:
      'They appear on your other devices. You choose there which apps are left out. Android shows a list, turn on tsynapse in it.',
    action: 'Open the list',
    repair: allowAccess,
    mayBeRestricted: true,
    isDone: (state) => state.mirrorAllowed,
  },
  {
    title: 'Keep working while the phone sleeps',
    reason: 'Otherwise Android holds everything back until you pick the phone up.',
    action: 'Allow it',
    repair: allowBattery,
    isDone: (state) => state.batteryUnrestricted,
  },
];

export const mayUseRoot = ({ root }: ServiceState): boolean => root?.use === 'off';

export const isSetUp = (state: ServiceState): boolean =>
  !mayUseRoot(state) && firstSteps.every(({ isDone }) => isDone(state));

export const isPhoneToSetUp = () =>
  tsynapseNative.services !== null && storage.getBoolean(storageKeys.phoneSetUp) !== true;

export const finishSetup = () => storage.set(storageKeys.phoneSetUp, true);
