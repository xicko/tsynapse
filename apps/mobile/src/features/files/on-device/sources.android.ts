import { tsynapseNative } from 'tsynapse-native';

import { chosenFrom } from './picked-file';
import type { ChosenFile } from './types';

type ChooseOptions = { readonly multiple: boolean };

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { documents } = tsynapseNative;
  if (!documents) throw new Error('This build cannot open files.');
  return (await documents.pick(multiple)).map(chosenFrom);
}

export const findSource = () => undefined;
