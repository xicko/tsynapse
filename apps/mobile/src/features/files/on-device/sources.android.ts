import { tsynapseNative, type Documents, type PickedDocument } from 'tsynapse-native';

import type { ChosenFile } from './types';

type ChooseOptions = { readonly multiple: boolean };

function documents(): Documents {
  if (!tsynapseNative.documents) throw new Error('This build cannot open files.');
  return tsynapseNative.documents;
}

function chosenFrom(picked: PickedDocument): ChosenFile {
  const { uri, name, mediaType, sizeBytes } = picked;
  return {
    name,
    mediaType: mediaType ?? undefined,
    sizeBytes,
    picked,
    keep: () => Promise.resolve(),
    discard: () => void documents().putDown(uri),
  };
}

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  return (await documents().pick(multiple)).map(chosenFrom);
}

export const findSource = () => undefined;
