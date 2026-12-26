import type { Api } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { decodeBase64 } from '../connection/bytes';

export const largestPicture = 10 * 1024 * 1024;

const pictureType = 'application/octet-stream';
const longestSending = 150_000;

const problemOf = (error: unknown) =>
  isMissing(error)
    ? 'The hub is older than this app and passes on no pictures. Update it.'
    : failureMessage(error);

type Target = { readonly api: Api; readonly terminalId: string; readonly computer: string };

export async function sendPicture(
  { api, terminalId, computer }: Target,
  address: string,
): Promise<string | undefined> {
  const bytes = decodeBase64(address.slice(address.indexOf(',') + 1));
  if (bytes.length > largestPicture) {
    showToast({
      title: 'The picture is too large',
      message: 'It may have at most 10 MB. Send it to the computer as a file instead.',
      tone: 'error',
    });
    return undefined;
  }
  showToast({ title: `Sending the picture to ${computer}` });
  try {
    const { text } = await unwrap(
      api.POST('/terminals/{terminalId}/pictures', {
        params: { path: { terminalId } },
        headers: { 'Content-Type': pictureType },
        body: '',
        bodySerializer: () => bytes,
        fetch: hubFetchWithin(longestSending),
      }),
    );
    return text;
  } catch (error) {
    showToast({ title: 'Picture not pasted', message: problemOf(error), tone: 'error' });
    return undefined;
  }
}
