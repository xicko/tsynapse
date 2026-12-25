import { create } from 'zustand';

const longParagraph = 400;
const unknownWords = '…';

export type LiveWords = {
  readonly settled: readonly string[];
  readonly open: string;
  readonly isWhole: boolean;
  readonly comesLater: boolean;
};

type LiveState = {
  readonly byDraft: Readonly<Record<string, LiveWords>>;
  readonly restsUntil: number;
  readonly begin: (draft: string, hasEarlier: boolean) => void;
  readonly change: (draft: string, fields: Partial<LiveWords>) => void;
  readonly forget: (draft: string) => void;
};

export const useLiveStore = create<LiveState>((set) => ({
  byDraft: {},
  restsUntil: 0,
  begin: (draft, hasEarlier) =>
    set(({ byDraft }) => ({
      byDraft: {
        ...byDraft,
        [draft]: byDraft[draft] ?? {
          settled: hasEarlier ? [unknownWords] : [],
          open: '',
          isWhole: !hasEarlier,
          comesLater: false,
        },
      },
    })),
  change: (draft, fields) =>
    set((state) => {
      const words = state.byDraft[draft];
      return words ? { byDraft: { ...state.byDraft, [draft]: { ...words, ...fields } } } : state;
    }),
  forget: (draft) => set(({ byDraft: { [draft]: _, ...byDraft } }) => ({ byDraft })),
}));

export const hasWords = ({ settled, open }: LiveWords) =>
  open !== '' || settled.some((paragraph) => paragraph !== unknownWords);

export function paragraphsWith(settled: readonly string[], words: string): readonly string[] {
  const last = settled.at(-1);
  if (last === undefined || last.length >= longParagraph) return [...settled, words];
  return [...settled.slice(0, -1), `${last} ${words}`];
}

export function hear(draft: string, words: string, areSettled: boolean): void {
  const { byDraft, change } = useLiveStore.getState();
  const settled = byDraft[draft]?.settled ?? [];
  change(draft, {
    comesLater: false,
    ...(areSettled ? { settled: paragraphsWith(settled, words), open: '' } : { open: words }),
  });
}

export function settleOpen(draft: string): void {
  const open = useLiveStore.getState().byDraft[draft]?.open;
  if (open) hear(draft, open, true);
}

export function wholeText(draft: string): string | undefined {
  const words = useLiveStore.getState().byDraft[draft];
  return words?.isWhole && words.settled.length > 0 ? words.settled.join(' ') : undefined;
}
