import { Reveal, StaleNotice } from '@tsynapse/ui';

import { useMissingParts, type usePageParts } from './missing-parts';

export function MissingLine({ parts }: { readonly parts: ReturnType<typeof usePageParts> }) {
  const missing = useMissingParts(parts);
  const askAgain = () => {
    for (const retry of missing.values()) retry();
  };
  return (
    <Reveal open={missing.size > 0}>
      <StaleNotice message={`Did not load: ${[...missing.keys()].join(', ')}`} onRetry={askAgain} />
    </Reveal>
  );
}
