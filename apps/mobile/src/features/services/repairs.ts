import {
  tsynapseNative,
  type BackgroundServices,
  type RootState,
  type RootStep,
} from 'tsynapse-native';

import { openScreen } from './open-screen';

export type Repair = {
  readonly step?: RootStep;
  readonly run: (services: BackgroundServices) => boolean | Promise<unknown> | undefined;
};

export const allowAccess: Repair = {
  step: 'access',
  run: (services) => services.openMirrorSettings(),
};

export const allowMessages: Repair = {
  step: 'messages',
  run: (services) => services.allowNotifications(),
};

export const allowBattery: Repair = {
  step: 'battery',
  run: (services) => services.askForUnrestrictedBattery(),
};

export const sendWaiting: Repair = {
  run: (services) => {
    services.sendWaiting();
    return undefined;
  },
};

export const askRootAgain: Repair = { run: () => tsynapseNative.root?.turnOn() };

export const goOnWithoutRoot: Repair = { run: () => tsynapseNative.root?.turnOff() };

function runWithoutRoot(repair: Repair, services: BackgroundServices, onChanged: () => void) {
  const result = repair.run(services);
  if (typeof result === 'boolean') openScreen(() => result);
  else void Promise.resolve(result).then(onChanged, onChanged);
}

type RepairTools = {
  readonly services: BackgroundServices;
  readonly root: RootState | null;
  readonly onChanged: () => void;
};

export function runRepair(repair: Repair, { services, root, onChanged }: RepairTools) {
  const goOn = () => runWithoutRoot(repair, services, onChanged);
  if (!repair.step || root?.use !== 'on' || !tsynapseNative.root) {
    goOn();
    return;
  }
  void tsynapseNative.root.setUp(repair.step).then((isDone) => {
    if (isDone) onChanged();
    else goOn();
  }, goOn);
}
