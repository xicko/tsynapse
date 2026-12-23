import type { BackgroundServices } from 'tsynapse-native';

import { openScreen } from './open-screen';

export type Repair = (services: BackgroundServices) => boolean | Promise<void> | undefined;

export const allowAccess: Repair = (services) => services.openMirrorSettings();
export const allowMessages: Repair = (services) => services.allowNotifications();
export const allowBattery: Repair = (services) => services.askForUnrestrictedBattery();

export const sendWaiting: Repair = (services) => {
  services.sendWaiting();
  return undefined;
};

export function runRepair(repair: Repair, services: BackgroundServices, onChanged: () => void) {
  const result = repair(services);
  if (typeof result === 'boolean') openScreen(() => result);
  else void Promise.resolve(result).then(onChanged, onChanged);
}
