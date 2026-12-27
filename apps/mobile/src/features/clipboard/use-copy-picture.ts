import type { Clip, ClipPicture } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useMutation } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { pictureFetch } from '@/hub/picture-request';
import { showFailure } from '@/hub/show-failure';

import { putPicture } from './put-picture';

export function useCopyPicture({ id }: Clip, { mediaType }: ClipPicture) {
  const { api } = useHub();
  return useMutation({
    gcTime: 0,
    mutationFn: () => {
      const asked = api.GET('/clips/{clipId}/picture', {
        params: { path: { clipId: id }, query: { copying: true } },
        parseAs: 'arrayBuffer',
        fetch: pictureFetch,
      });
      return putPicture(
        asked.then(({ data = new ArrayBuffer(0) }) => data),
        mediaType,
      );
    },
    onSuccess: () => showToast({ title: 'Copied. You can paste it here now' }),
    onError: (error) => showFailure('Could not copy', error),
  });
}
