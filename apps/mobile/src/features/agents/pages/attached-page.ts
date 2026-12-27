import { create } from 'zustand';

import { isUuid } from '@/components/is-uuid';

const prefix = 'attached-';

type AttachedNames = {
  readonly names: Readonly<Record<string, string>>;
  readonly remember: (attachmentId: string, name: string) => void;
};

export const useAttachedNamesStore = create<AttachedNames>((set) => ({
  names: {},
  remember: (attachmentId, name) =>
    set(({ names }) => ({ names: { ...names, [attachmentId]: name } })),
}));

export const attachedPage = (attachmentId: string) => `${prefix}${attachmentId}`;

export function attachedIn(pageId: string): string | undefined {
  const attachmentId = pageId.startsWith(prefix) ? pageId.slice(prefix.length) : undefined;
  return isUuid(attachmentId) ? attachmentId : undefined;
}
