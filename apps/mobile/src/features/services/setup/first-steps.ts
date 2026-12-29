import { t } from '@lingui/core/macro';
import { tsynapseNative, type ServiceState } from 'tsynapse-native';

import { storage, storageKeys } from '@/storage/storage';

import { allowAccess, allowBattery, allowMessages, type Repair, sendCodes } from '../repairs';

export type FirstStep = {
  readonly title: string;
  readonly reason: string;
  readonly action: string;
  readonly repair: Repair;
  readonly mayBeRestricted?: boolean;
  readonly isDone: (state: ServiceState) => boolean;
};

const firstSteps: readonly FirstStep[] = [
  {
    title: t`Show messages of your devices`,
    reason: t`Files that arrive, reminders and requests of agents appear as notifications.`,
    action: t`Allow notifications`,
    repair: allowMessages,
    isDone: (state) => state.notificationsAllowed,
  },
  {
    title: t`Send the notifications of this phone`,
    reason: t`You choose later which apps are left out. Turn on tsynapse in the list.`,
    action: t`Open the list`,
    repair: allowAccess,
    mayBeRestricted: true,
    isDone: (state) => state.mirrorAllowed,
  },
  {
    title: t`Keep working while the phone sleeps`,
    reason: t`Otherwise Android delays everything until you pick up the phone.`,
    action: t`Allow it`,
    repair: allowBattery,
    isDone: (state) => state.batteryUnrestricted,
  },
];

export function stepsFor(state: ServiceState): readonly FirstStep[] {
  if (!state.missesOneTimeCodes) return firstSteps;
  const codes: FirstStep = {
    title: t`Send one-time codes`,
    reason: t`Android hides them. Without this your other devices see only who sent them.`,
    ...sendCodes(state.root),
    isDone: ({ missesOneTimeCodes }) => !missesOneTimeCodes,
  };
  return [...firstSteps, codes];
}

export const mayUseRoot = ({ root }: ServiceState): boolean => root?.use === 'off';

export const isSetUp = (state: ServiceState): boolean =>
  !mayUseRoot(state) && stepsFor(state).every(({ isDone }) => isDone(state));

export const isPhoneToSetUp = () =>
  tsynapseNative.services !== null && storage.getBoolean(storageKeys.phoneSetUp) !== true;

export const finishSetup = () => storage.set(storageKeys.phoneSetUp, true);
