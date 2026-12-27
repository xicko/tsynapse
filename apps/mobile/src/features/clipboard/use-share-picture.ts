import { t } from '@lingui/core/macro';
import { useMutation } from '@tanstack/react-query';

import type { Bytes } from '@/features/terminals/connection/bytes';
import { useHub } from '@/hub/hub-session';
import { mayBeSent, pictureRequest } from '@/hub/picture-request';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { clipKeys } from './keys';

export function useSharePicture() {
  const { api, queryClient } = useHub();
  const { mutate, isPending } = useMutation({
    gcTime: 0,
    mutationFn: (picture: Bytes) => unwrap(api.POST('/clips/pictures', pictureRequest(picture))),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clipKeys.lists }),
    onError: (error) => showFailure(t`Not shared`, error),
  });
  const share = (picture: Bytes) => {
    if (mayBeSent(picture, t`Send it as a file.`)) mutate(picture);
  };
  return { share, isPending };
}
