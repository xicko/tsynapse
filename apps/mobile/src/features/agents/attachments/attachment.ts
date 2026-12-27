import { plural, t } from '@lingui/core/macro';
import { apiUrl, type AgentAttachment } from '@tsynapse/api';

import { inAList } from '@/language/in-a-list';

export const mostAttachments = 20;
export const largestFile = 50 << 20;
export const largestPicture = 7_000_000;
export const longestSide = 2_000;
export const unknownType = 'application/octet-stream';

const shownTypes = new Set(['image/png', 'image/jpeg', 'image/gif', 'image/webp']);

export type Attached = {
  readonly key: string;
  readonly name: string;
  readonly mediaType: string;
  readonly sizeBytes: number;
  readonly id?: string | undefined;
};

export type Progress =
  | { readonly name: 'preparing' }
  | { readonly name: 'uploading'; readonly share: number }
  | { readonly name: 'failed'; readonly problem: string; readonly again: boolean };

export const isShown = (mediaType: string | undefined) =>
  mediaType !== undefined && shownTypes.has(mediaType);

export const attachmentAddress = (hubUrl: string, id: string) =>
  `${apiUrl(hubUrl)}/agent-attachments/${id}/content`;

export const attachedFrom = (attachments: readonly AgentAttachment[]): readonly Attached[] =>
  attachments.map((attachment) => ({ key: attachment.id, ...attachment }));

export function describeAttachments(
  attachments: readonly Pick<AgentAttachment, 'mediaType'>[],
): string {
  const pictures = attachments.filter(({ mediaType }) => isShown(mediaType)).length;
  const files = attachments.length - pictures;
  const picturesText = plural(pictures, { one: '# picture', other: '# pictures' });
  const filesText = plural(files, { one: '# file', other: '# files' });
  if (pictures > 0 && files > 0) return t`${picturesText} and ${filesText}`;
  if (pictures > 0) return picturesText;
  return files > 0 ? filesText : '';
}
