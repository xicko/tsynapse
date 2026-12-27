import type { AgentExcerpt } from '@tsynapse/api';
import { Text } from 'tamagui';

import { revealHidden } from '../text/plain-text';

type ExcerptTextProps = {
  readonly excerpt: Pick<AgentExcerpt, 'kind' | 'before' | 'match' | 'after'>;
};

export function ExcerptText({ excerpt: { kind, before, match, after } }: ExcerptTextProps) {
  return (
    <Text fontSize="$2" color="$textMuted" numberOfLines={3}>
      {kind === 'prompt' ? 'You: ' : ''}
      {revealHidden(before)}
      <Text fontSize="$2" fontWeight="600" color="$color" bg="$infoSurface">
        {revealHidden(match)}
      </Text>
      {revealHidden(after)}
    </Text>
  );
}
