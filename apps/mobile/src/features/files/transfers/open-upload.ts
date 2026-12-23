import type { Api } from '@tsynapse/api';

import { unwrap } from '@/hub/unwrap';

import { askWithGroup } from './sent-group';
import type { UploadRecord } from './transfer';

const anyMediaType = 'application/octet-stream';
const mediaTypeShape = /^[\w!#$&^.+-]+\/[\w!#$&^.+-]+$/;

export function openUpload(api: Api, record: UploadRecord) {
  const { name, sizeBytes, sha256, mediaType = '', keepSeconds, idempotencyKey } = record;
  const { recipientId } = record;
  return askWithGroup(record, (inGroup) =>
    unwrap(
      api.POST('/uploads', {
        params: { header: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : {} },
        body: {
          name,
          sizeBytes,
          mediaType: mediaTypeShape.test(mediaType) ? mediaType : anyMediaType,
          ...(sha256 ? { sha256 } : {}),
          ...(keepSeconds ? { keepSeconds } : {}),
          ...(recipientId ? { recipientId } : {}),
          ...inGroup,
        },
      }),
    ),
  );
}
