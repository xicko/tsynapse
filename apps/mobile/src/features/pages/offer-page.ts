import { t } from '@lingui/core/macro';
import { useMutation } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';

import { pageKeys } from './keys';
import type { PageComputer } from './page-computers';

type Offer = { readonly url: string; readonly computer: PageComputer };

export function usePageOffer() {
  const { api } = useHub();
  const { mutate } = useMutation({
    mutationKey: pageKeys.open,
    mutationFn: async ({ url, computer }: Offer) => {
      await api.POST('/devices/{deviceId}/opened-pages', {
        params: { path: { deviceId: computer.id } },
        body: { url },
      });
    },
    onSuccess: (_, { computer: { name, online } }) =>
      online
        ? showToast({ title: t`Sent to ${name}`, message: t`Press the message there to open it.` })
        : showToast({
            title: t`${name} is off now`,
            message: t`It gets the message when it is on again within a day.`,
          }),
    onError: (failure, { computer }) =>
      showToast({
        title: t`Not sent to ${{ name: computer.name }}`,
        message: failureMessage(failure),
        tone: 'error',
      }),
  });
  return (url: string, computer: PageComputer) => mutate({ url, computer });
}
