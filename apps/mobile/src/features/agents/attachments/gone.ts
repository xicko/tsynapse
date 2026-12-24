import { ApiError } from '@tsynapse/api';

const gone = 'urn:tsynapse:attachment-gone';

export const isAttachmentGone = (error: unknown) =>
  error instanceof ApiError && error.problem?.type === gone;
