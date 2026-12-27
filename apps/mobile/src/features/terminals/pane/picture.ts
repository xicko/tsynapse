import { t } from '@lingui/core/macro';
import type { Api } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { isMissing } from '@/hub/is-missing';
import { hubTooOld } from '@/hub/needs-update';
import { mayBeSent, pictureRequest } from '@/hub/picture-request';
import { unwrap } from '@/hub/unwrap';

import { decodeBase64 } from '../connection/bytes';

const problemOf = (error: unknown) => (isMissing(error) ? hubTooOld : failureMessage(error));

type Target = { readonly api: Api; readonly terminalId: string; readonly computer: string };

export const pictureAt = (address: string) => decodeBase64(address.slice(address.indexOf(',') + 1));

export async function sendPicture(
  { api, terminalId, computer }: Target,
  address: string,
): Promise<string | undefined> {
  const picture = pictureAt(address);
  if (!mayBeSent(picture, t`Send it to the computer as a file instead.`)) return undefined;
  showToast({ title: t`Sending the picture to ${computer}` });
  try {
    const { text } = await unwrap(
      api.POST('/terminals/{terminalId}/pictures', {
        params: { path: { terminalId } },
        ...pictureRequest(picture),
      }),
    );
    return text;
  } catch (error) {
    showToast({ title: t`Picture not pasted`, message: problemOf(error), tone: 'error' });
    return undefined;
  }
}
