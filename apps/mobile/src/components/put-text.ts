import { setStringAsync, type SetStringOptions } from 'expo-clipboard';

export type Secrecy = { readonly isSecret?: boolean | undefined; readonly until?: string };

function hiddenOptions(until: string | undefined): SetStringOptions {
  const ending = until === undefined ? {} : { expiresAt: new Date(until) };
  return { android: { isSensitive: true }, ios: { localOnly: true, ...ending } };
}

export const putText = (text: string, { isSecret = false, until }: Secrecy): Promise<boolean> =>
  isSecret ? setStringAsync(text, hiddenOptions(until)) : setStringAsync(text);
