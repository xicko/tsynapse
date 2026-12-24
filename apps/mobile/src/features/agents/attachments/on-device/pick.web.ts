import type { NamedFile } from '@/features/files/on-device/dropped-files';

import { contentOf } from './content.web';
import type { Picked } from './types';

type Wanted = { readonly accept?: string; readonly capture?: string };

export const pickedFrom = ({ file, name }: Omit<NamedFile, 'folder'>): Picked => ({
  name,
  content: contentOf(file),
});

async function open({ accept, capture }: Wanted): Promise<readonly Picked[]> {
  const input = document.createElement('input');
  input.type = 'file';
  input.multiple = capture === undefined;
  input.hidden = true;
  if (accept) input.accept = accept;
  if (capture) input.setAttribute('capture', capture);
  document.body.append(input);
  const chosen = new Promise<readonly File[]>((resolve) => {
    input.addEventListener('change', () => resolve(Array.from(input.files ?? [])));
    input.addEventListener('cancel', () => resolve([]));
  });
  input.click();
  const files = await chosen;
  input.remove();
  return files.map((file) => pickedFrom({ file, name: file.name }));
}

export const offersCamera = () => window.matchMedia('(pointer: coarse)').matches;

export const pickPhotos = (_atMost: number) => open({ accept: 'image/*' });
export const takePhoto = () => open({ accept: 'image/*', capture: 'environment' });
export const pickFiles = () => open({});
