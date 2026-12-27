import Constants from 'expo-constants';

export function ownContract(): string | undefined {
  const contract: unknown = Constants.expoConfig?.extra?.['contract'];
  return typeof contract === 'string' ? contract : undefined;
}
