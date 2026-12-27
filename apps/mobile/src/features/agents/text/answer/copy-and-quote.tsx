import { t } from '@lingui/core/macro';
import { Copy } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';

import { QuoteButton } from '../quote/quote-button';
import { useQuoteDraft } from '../quote/quote-into';

const names = {
  answer: {
    name: t({ message: 'Answer', context: 'what an agent answered' }),
    copy: t`Copy answer`,
  },
  document: { name: t`Document`, copy: t`Copy document` },
  opinion: { name: t`Opinion`, copy: t`Copy opinion` },
} as const;

export type Copied = keyof typeof names;
type CopyAndQuoteProps = { readonly text: string; readonly what: Copied };

export function CopyAndQuote({ text, what }: CopyAndQuoteProps) {
  const draftName = useQuoteDraft();
  const { name, copy } = names[what];
  return (
    <>
      <Button
        look="outline"
        icon={Copy}
        color="$textMuted"
        onPress={() => void copyText(text, name)}
      >
        {copy}
      </Button>
      {draftName ? <QuoteButton answer={text} draftName={draftName} /> : null}
    </>
  );
}
