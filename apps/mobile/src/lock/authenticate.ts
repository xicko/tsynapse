import {
  authenticateAsync,
  getEnrolledLevelAsync,
  hasHardwareAsync,
  isEnrolledAsync,
  SecurityLevel,
} from 'expo-local-authentication';

export async function findLockProblem(): Promise<string | undefined> {
  if (!(await hasHardwareAsync())) return 'This device has no biometric reader.';
  if (!(await isEnrolledAsync())) return 'Set up a fingerprint or face on this device first.';
  return undefined;
}

export async function deviceIsUnprotected(): Promise<boolean> {
  return (await getEnrolledLevelAsync()) === SecurityLevel.NONE;
}

export async function authenticate(): Promise<boolean> {
  return (await authenticateAsync({ promptMessage: 'Unlock tsynapse' })).success;
}
