const inNoName = /[\\/:*?"<>|\p{C}\s]+/gu;
const oddEnds = /^[.-]+|[.-]+$/g;

export function newFolderPath(root: string | undefined, name: string): string {
  if (!root) return '';
  const separator = root.includes('\\') ? '\\' : '/';
  const above = root.endsWith(separator) ? root : `${root}${separator}`;
  return `${above}${name.trim().replace(inNoName, '-').replace(oddEnds, '')}`;
}
