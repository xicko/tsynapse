import { createContext, use, type ReactNode } from 'react';

const DraftName = createContext<string | undefined>(undefined);

export const useQuoteDraft = (): string | undefined => use(DraftName);

type QuoteIntoProps = { readonly draftName: string; readonly children: ReactNode };

export function QuoteInto({ draftName, children }: QuoteIntoProps) {
  return <DraftName value={draftName}>{children}</DraftName>;
}
