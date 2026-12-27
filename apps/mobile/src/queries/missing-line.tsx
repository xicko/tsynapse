import { HearsFailures, Reveal, StaleNotice } from '@tsynapse/ui';

import { useMissingParts, type PageParts } from './missing-parts';

export function MissingLine({ parts }: { readonly parts: PageParts }) {
  const missing = useMissingParts(parts);
  const names = [...new Set(missing.map(({ what }) => what))];
  const askAgain = () => {
    for (const { retry } of missing) retry();
  };
  return (
    <HearsFailures onSaid={undefined}>
      <Reveal open={missing.length > 0}>
        <StaleNotice message={`Did not load: ${names.join(', ')}`} onRetry={askAgain} />
      </Reveal>
    </HearsFailures>
  );
}
