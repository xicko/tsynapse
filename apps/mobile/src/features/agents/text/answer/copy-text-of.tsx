import { t } from '@lingui/core/macro';

import { QuietCopy } from '@/components/copy-button';

const names = {
  answer: t`Copy answer`,
  document: t`Copy document`,
  opinion: t`Copy opinion`,
} as const;

export type Copied = keyof typeof names;
type CopyTextOfProps = { readonly text: string; readonly what: Copied };

export const CopyTextOf = ({ text, what }: CopyTextOfProps) => (
  <QuietCopy label={names[what]} text={text} />
);
