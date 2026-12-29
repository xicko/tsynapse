import { t } from '@lingui/core/macro';
import { HearsFailures, Reveal, StaleNotice } from '@tsynapse/ui';

import { useAskAgain } from './ask-again';
import { useMissingParts, type PageParts } from './missing-parts';

type MissingLineProps = { readonly parts: PageParts; readonly inGap?: '$4' };

export function MissingLine({ parts, inGap }: MissingLineProps) {
  const missing = useMissingParts(parts);
  const failed = missing.filter(({ isLate }) => !isLate);
  const areLate = failed.length === 0;
  const names = [...new Set((areLate ? missing : failed).map(({ what }) => what))].join(', ');
  const askLateAgain = useAskAgain();
  const askAgain = () => {
    for (const { retry } of failed) retry();
  };
  return (
    <HearsFailures onSaid={undefined}>
      <Reveal open={missing.length > 0} inGap={inGap}>
        <StaleNotice
          message={areLate ? t`Still loading: ${names}` : t`Did not load: ${names}`}
          onRetry={areLate ? askLateAgain : askAgain}
        />
      </Reveal>
    </HearsFailures>
  );
}
