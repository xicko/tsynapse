type Dragged = Pick<DataTransfer, 'types'>;
type Dropped = {
  readonly items: ArrayLike<Pick<DataTransferItem, 'kind' | 'getAsFile' | 'webkitGetAsEntry'>>;
};

export function carriesFiles(dragged: Dragged | null): boolean {
  return dragged?.types.includes('Files') ?? false;
}

export function readDrop({ items }: Dropped) {
  const dropped = Array.from(items).filter(({ kind }) => kind === 'file');
  const files = dropped.flatMap((item) => {
    if (item.webkitGetAsEntry()?.isDirectory) return [];
    return item.getAsFile() ?? [];
  });
  return { files, folders: dropped.length - files.length };
}
