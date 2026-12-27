import { t } from '@lingui/core/macro';
import {
  authenticateAsync,
  getEnrolledLevelAsync,
  hasHardwareAsync,
  isEnrolledAsync,
  SecurityLevel,
} from 'expo-local-authentication';
import { Platform } from 'react-native';

import { useLockStore } from './lock-store';

export async function findLockProblem(): Promise<string | undefined> {
  if (!(await hasHardwareAsync())) return t`This device has no biometric reader.`;
  if (!(await isEnrolledAsync())) return t`Set up a fingerprint or face on this device first.`;
  return undefined;
}

export async function deviceIsUnprotected(): Promise<boolean> {
  return (await getEnrolledLevelAsync()) === SecurityLevel.NONE;
}

export async function authenticate(promptMessage = t`Unlock tsynapse`): Promise<boolean> {
  const { ask, answered } = useLockStore.getState();
  ask();
  let recognised = false;
  try {
    recognised = (await authenticateAsync({ promptMessage })).success;
  } finally {
    answered(recognised);
  }
  return recognised;
}

export async function ownerAgrees(promptMessage: string): Promise<boolean> {
  if (Platform.OS === 'web' || (await deviceIsUnprotected())) return true;
  return authenticate(promptMessage);
}
