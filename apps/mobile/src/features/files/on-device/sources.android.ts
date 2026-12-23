import { tsynapseNative } from 'tsynapse-native';

import { emptyFolder, mostFiles, tooMany } from './dropped-files';
import { chosenFrom } from './picked-file';
import type { ChooseFolder, ChosenFile } from './types';

type ChooseOptions = { readonly multiple: boolean };

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { documents } = tsynapseNative;
  if (!documents) throw new Error('This build cannot open files.');
  return (await documents.pick(multiple)).map(chosenFrom);
}

export const chooseFolder: ChooseFolder | undefined = async () => {
  const { documents } = tsynapseNative;
  if (!documents) throw new Error('This build cannot open folders.');
  const picked = await documents.pickFolder(mostFiles);
  if (!picked) return { files: [] };
  if (picked.tooMany) return { files: [], problem: tooMany };
  const files = picked.files.map((file) => ({ ...chosenFrom(file), folder: file.folder }));
  return files.length > 0 ? { files } : { files, problem: emptyFolder };
};

export const findSource = () => undefined;
