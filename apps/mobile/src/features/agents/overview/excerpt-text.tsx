import { t } from '@lingui/core/macro';
import type { AgentExcerpt } from '@tsynapse/api';

import { Text, TextPart } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';

type ExcerptTextProps = {
  readonly excerpt: Pick<AgentExcerpt, 'kind' | 'before' | 'match' | 'after'>;
};

export function ExcerptText({ excerpt: { kind, before, match, after } }: ExcerptTextProps) {
  return (
    <Text fontSize="$2" color="$textMuted" numberOfLines={3}>
      {kind === 'prompt' ? t`You: ` : ''}
      {revealHidden(before)}
      <TextPart fontSize="$2" fontWeight="600" color="$color" bg="$infoSurface">
        {revealHidden(match)}
      </TextPart>
      {revealHidden(after)}
    </Text>
  );
}
