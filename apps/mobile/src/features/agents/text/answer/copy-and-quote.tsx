import { Copy } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';

import { QuoteButton } from '../quote/quote-button';
import { useQuoteDraft } from '../quote/quote-into';

type CopyAndQuoteProps = { readonly text: string; readonly what: 'answer' | 'opinion' };

const names = { answer: 'Answer', opinion: 'Opinion' } as const;

export function CopyAndQuote({ text, what }: CopyAndQuoteProps) {
  const draftName = useQuoteDraft();
  return (
    <>
      <Button
        look="outline"
        icon={Copy}
        color="$textMuted"
        onPress={() => void copyText(text, names[what])}
      >
        {`Copy ${what}`}
      </Button>
      {draftName ? <QuoteButton answer={text} draftName={draftName} /> : null}
    </>
  );
}
