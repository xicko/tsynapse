import {
  authenticateAsync,
  getEnrolledLevelAsync,
  hasHardwareAsync,
  isEnrolledAsync,
  SecurityLevel,
} from 'expo-local-authentication';
import { Platform } from 'react-native';

export async function findLockProblem(): Promise<string | undefined> {
  if (!(await hasHardwareAsync())) return 'This device has no biometric reader.';
  if (!(await isEnrolledAsync())) return 'Set up a fingerprint or face on this device first.';
  return undefined;
}

export async function deviceIsUnprotected(): Promise<boolean> {
  return (await getEnrolledLevelAsync()) === SecurityLevel.NONE;
}

export async function authenticate(promptMessage = 'Unlock tsynapse'): Promise<boolean> {
  return (await authenticateAsync({ promptMessage })).success;
}

export async function ownerAgrees(promptMessage: string): Promise<boolean> {
  if (Platform.OS === 'web' || (await deviceIsUnprotected())) return true;
  return authenticate(promptMessage);
}
