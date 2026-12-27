import { t } from '@lingui/core/macro';
import type { Clip, ClipPicture } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useMutation } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';

import { loadPicture } from './load-picture';
import { putPicture } from './put-picture';

export function useCopyPicture({ id }: Clip, { mediaType }: ClipPicture) {
  const { api } = useHub();
  return useMutation({
    gcTime: 0,
    mutationFn: () => putPicture(loadPicture(api, id), mediaType),
    onSuccess: () => showToast({ title: t`Copied. You can paste it here now` }),
    onError: (error) => showFailure(t`Could not copy`, error),
  });
}
