import Constants from 'expo-constants';

export function ownRelease(): string | undefined {
  const release: unknown = Constants.expoConfig?.extra?.['release'];
  return typeof release === 'string' && release !== '' ? release : undefined;
}
