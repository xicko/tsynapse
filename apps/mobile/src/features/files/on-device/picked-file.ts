import { tsynapseNative, type PickedDocument } from 'tsynapse-native';

import type { ChosenFile } from './types';

export function chosenFrom(picked: PickedDocument): ChosenFile {
  const { uri, name, mediaType, sizeBytes } = picked;
  return {
    name,
    mediaType: mediaType ?? undefined,
    sizeBytes,
    picked,
    canBeFetched: tsynapseNative.transfers?.handsOutFiles() === true,
    keep: () => Promise.resolve(),
    discard: () => void tsynapseNative.documents?.putDown(uri),
  };
}
