import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { hubFetchWithin } from './hub-fetch';

const longestWait = 150_000;
const binaryType = 'application/octet-stream';

export const largestPicture = 10 * 1024 * 1024;

export const pictureFetch = hubFetchWithin(longestWait);

export const pictureRequest = (picture: Uint8Array<ArrayBuffer>) => ({
  headers: { 'Content-Type': binaryType },
  body: '',
  bodySerializer: () => picture,
  fetch: pictureFetch,
});

export function mayBeSent({ length }: Uint8Array, otherwise: string): boolean {
  if (length <= largestPicture) return true;
  showToast({
    title: t`The picture is too large`,
    message: t`It may have at most 10 MB. ${otherwise}`,
    tone: 'error',
  });
  return false;
}
