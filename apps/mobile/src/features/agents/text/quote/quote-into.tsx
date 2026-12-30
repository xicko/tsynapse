import { createContext, use, useMemo, type ReactNode } from 'react';

import { useHub } from '@/hub/hub-session';

export type QuoteDraft = { readonly hubUrl: string; readonly draftName: string };

const DraftOfQuotes = createContext<QuoteDraft | undefined>(undefined);

export const useQuoteDraft = (): QuoteDraft | undefined => use(DraftOfQuotes);

type QuoteIntoProps = { readonly draftName: string; readonly children: ReactNode };

export function QuoteInto({ draftName, children }: QuoteIntoProps) {
  const { hubUrl } = useHub();
  const draft = useMemo(() => ({ hubUrl, draftName }), [hubUrl, draftName]);
  return <DraftOfQuotes value={draft}>{children}</DraftOfQuotes>;
}
