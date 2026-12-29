import { t } from '@lingui/core/macro';
import { router } from 'expo-router';
import {
  tsynapseNative,
  type BackgroundServices,
  type RootResult,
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

async function sendCodesWithRoot(ask: () => Promise<RootResult> | undefined) {
  if ((await ask()) !== 'done') router.push('/services');
}

export function sendCodes(root: RootState | null): { action: string; repair: Repair } {
  const phoneRoot = tsynapseNative.root;
  if (phoneRoot && root?.use === 'on') {
    return {
      action: t`Allow it`,
      repair: { run: () => sendCodesWithRoot(() => phoneRoot.sendCodes(true)) },
    };
  }
  if (phoneRoot && root?.use === 'off') {
    return {
      action: t`Use root`,
      repair: { run: () => sendCodesWithRoot(() => phoneRoot.turnOn()) },
    };
  }
  return {
    action: t`Show how`,
    repair: {
      run: () => {
        router.push('/services');
        return undefined;
      },
    },
  };
}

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
