import type { File as HubFile } from '@tsynapse/api';

import type { ItemGroup } from '@/queries/grouped-list';

const inOrder = (one: string, other: string) =>
  one.localeCompare(other, undefined, { numeric: true, sensitivity: 'base' });

export function filesByFolder(files: readonly HubFile[]): readonly ItemGroup<HubFile>[] {
  const folders = new Map<string, HubFile[]>();
  for (const file of files) {
    const folder = file.folder ?? '';
    const known = folders.get(folder);
    if (known) known.push(file);
    else folders.set(folder, [file]);
  }
  return [...folders]
    .sort(([one], [other]) => inOrder(one, other))
    .map(([label, items]) => ({
      label,
      items: items.sort((one, other) => inOrder(one.name, other.name)),
    }));
}
