import { t } from '@lingui/core/macro';
import { Quote } from '@tamagui/lucide-icons';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import { addToDraft } from '@/drafts/use-draft';

import { asQuote } from './quotable';
import { useQuoteDraft } from './quote-into';
import { openQuote } from './quote-sheet';
import { selectedText } from './selected-text';

export function useQuoteAction(answer: string | undefined): readonly QuietAction[] {
  const draft = useQuoteDraft();
  if (answer === undefined || !draft) return [];
  const { hubUrl, draftName } = draft;
  const quote = () => {
    const selected = selectedText();
    if (selected) addToDraft(hubUrl, draftName, asQuote(selected));
    else openQuote({ answer, draftName });
  };
  return [{ name: 'quote', words: t`Quote`, icon: Quote, run: quote }];
}
