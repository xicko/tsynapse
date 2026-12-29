import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { File, Paths } from 'expo-file-system';

import { failureMessage } from '@/hub/failure';

import { pictureAt } from '../pane/picture';

const kindOf = (address: string) => /^data:image\/(\w+)/.exec(address)?.[1] ?? 'png';

export async function savePicture(address: string): Promise<string | undefined> {
  const file = new File(Paths.cache, `picture-${Date.now()}.${kindOf(address)}`);
  try {
    await file.write(pictureAt(address));
    return decodeURIComponent(new URL(file.uri).pathname);
  } catch (error) {
    showToast({ title: t`Picture not pasted`, message: failureMessage(error), tone: 'error' });
    return undefined;
  }
}
