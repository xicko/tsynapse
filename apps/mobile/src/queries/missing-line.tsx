import { t } from '@lingui/core/macro';
import { HearsFailures, Reveal, StaleNotice } from '@tsynapse/ui';

import { useMissingParts, type PageParts } from './missing-parts';

type MissingLineProps = { readonly parts: PageParts; readonly inGap?: '$4' };

export function MissingLine({ parts, inGap }: MissingLineProps) {
  const missing = useMissingParts(parts);
  const names = [...new Set(missing.map(({ what }) => what))].join(', ');
  const askAgain = () => {
    for (const { retry } of missing) retry();
  };
  return (
    <HearsFailures onSaid={undefined}>
      <Reveal open={missing.length > 0} inGap={inGap}>
        <StaleNotice message={t`Did not load: ${names}`} onRetry={askAgain} />
      </Reveal>
    </HearsFailures>
  );
}
