import { getDocumentAsync, type DocumentPickerAsset } from 'expo-document-picker';
import { File } from 'expo-file-system';

import { placeForCopy } from './kept-copies';
import type { ChooseFolder, ChosenFile } from './types';

export {
  dropCopy as dropSource,
  dropUnknownCopies as dropUnknownSources,
  findCopy as findSource,
} from './kept-copies';

type ChooseOptions = { readonly multiple: boolean };

function chosenFrom({ uri, name, mimeType }: DocumentPickerAsset): ChosenFile {
  return {
    name,
    mediaType: mimeType,
    sizeBytes: new File(uri).size,
    keep: async (transferId) => {
      await new File(uri).move(placeForCopy(transferId), { overwrite: true });
    },
    discard: () => {
      const picked = new File(uri);
      if (picked.exists) picked.delete();
    },
  };
}

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { assets } = await getDocumentAsync({ multiple, copyToCacheDirectory: true });
  return (assets ?? []).map(chosenFrom);
}

export const chooseFolder: ChooseFolder | undefined = undefined;
