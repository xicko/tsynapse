import { create } from 'zustand';

const prefix = 'attached-';

type AttachedNames = {
  readonly names: Readonly<Record<string, string>>;
  readonly remember: (attachmentId: string, name: string) => void;
};

export const useAttachedNames = create<AttachedNames>((set) => ({
  names: {},
  remember: (attachmentId, name) =>
    set(({ names }) => ({ names: { ...names, [attachmentId]: name } })),
}));

export const attachedPage = (attachmentId: string) => `${prefix}${attachmentId}`;

export const attachedIn = (pageId: string): string | undefined =>
  pageId.startsWith(prefix) ? pageId.slice(prefix.length) : undefined;
