import { HearsFailures, Reveal, StaleNotice } from '@tsynapse/ui';

import { useMissingParts, type PageParts } from './missing-parts';

export function MissingLine({ parts }: { readonly parts: PageParts }) {
  const missing = useMissingParts(parts);
  const askAgain = () => {
    for (const retry of missing.values()) retry();
  };
  return (
    <HearsFailures onSaid={undefined}>
      <Reveal open={missing.size > 0}>
        <StaleNotice
          message={`Did not load: ${[...missing.keys()].join(', ')}`}
          onRetry={askAgain}
        />
      </Reveal>
    </HearsFailures>
  );
}
