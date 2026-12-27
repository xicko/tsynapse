import { HearsFailures, Reveal, StaleNotice } from '@tsynapse/ui';

import { useMissingParts, type PageParts } from './missing-parts';

type MissingLineProps = { readonly parts: PageParts; readonly inGap?: '$4' };

export function MissingLine({ parts, inGap }: MissingLineProps) {
  const missing = useMissingParts(parts);
  const names = [...new Set(missing.map(({ what }) => what))];
  const askAgain = () => {
    for (const { retry } of missing) retry();
  };
  return (
    <HearsFailures onSaid={undefined}>
      <Reveal open={missing.length > 0} inGap={inGap}>
        <StaleNotice message={`Did not load: ${names.join(', ')}`} onRetry={askAgain} />
      </Reveal>
    </HearsFailures>
  );
}
