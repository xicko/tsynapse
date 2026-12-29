import { t } from '@lingui/core/macro';

import { bundlesOf } from './bundles';
import { formatBytes } from './file-facts';
import { useFileSpace } from './files-queries';
import { mostFiles, tooMany } from './on-device/dropped-files';
import type { ChosenFile } from './on-device/types';

const largestFile = 64 * 1024 ** 3;

export function useRoomProblem(
  files: readonly ChosenFile[],
  straight: boolean,
): string | undefined {
  const { data: space } = useFileSpace();
  const tooLarge = files.find(({ sizeBytes }) => sizeBytes > largestFile);
  if (tooLarge) {
    return t`A file can have up to ${{ bytes: formatBytes(largestFile) }}. "${{ name: tooLarge.name }}" is larger.`;
  }
  const tooFull = bundlesOf(files).find((bundle) => bundle.files.length > mostFiles);
  if (tooFull) return tooMany(tooFull.files.length);
  if (straight) return undefined;
  const needed = files.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);
  if (!space || needed <= space.availableBytes) return undefined;
  return t`This needs ${{ needed: formatBytes(needed) }}, and the hub has ${{ free: formatBytes(space.availableBytes) }} free.`;
}
