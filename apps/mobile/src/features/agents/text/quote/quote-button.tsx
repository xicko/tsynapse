import { t } from '@lingui/core/macro';
import { Quote } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { addToDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';

import { asQuote } from './quotable';
import { openQuote } from './quote-sheet';
import { selectedText } from './selected-text';

type QuoteButtonProps = { readonly answer: string; readonly draftName: string };

export function QuoteButton({ answer, draftName }: QuoteButtonProps) {
  const { hubUrl } = useHub();
  const quote = () => {
    const selected = selectedText();
    if (selected) addToDraft(hubUrl, draftName, asQuote(selected));
    else openQuote({ answer, draftName });
  };
  return (
    <Button look="outline" icon={Quote} color="$textMuted" onPress={quote}>
      {t`Quote`}
    </Button>
  );
}
