import { t } from '@lingui/core/macro';
import { ChevronRight, FileText, PanelsTopLeft } from '@tamagui/lucide-icons';
import type { AgentEvent } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { formatBytes } from '@/features/files/file-facts';
import { clockTime } from '@/time/format-time';

import { CardButton } from '../card-button';

import { usePages } from './pages-of';

type PageCardProps = { readonly event: AgentEvent; readonly now: number };

export function PageCard({ event, now }: PageCardProps) {
  const pages = usePages();
  const { text = '', attachments: [content] = [], at } = event;
  const title = revealHidden(text);
  const isDocument = content?.mediaType === 'text/markdown';
  const from = isDocument ? t`Document from the agent` : t`Page from the agent`;
  const Icon = isDocument ? FileText : PanelsTopLeft;
  const facts = content
    ? [from, formatBytes(content.sizeBytes), clockTime(at, now)]
    : [t`Page from the agent, no longer on the hub`, clockTime(at, now)];
  return (
    <CardButton
      label={content ? t`Open the page ${title}` : t`The page ${title} is no longer on the hub`}
      onPress={content && pages ? () => pages.open(content.id) : undefined}
    >
      <XStack items="center" gap="$3">
        <View shrink={0}>
          <Icon size="$icon.large" color="$textMuted" />
        </View>
        <YStack flex={1} minW={0} gap="$1">
          <Text fontWeight="600" numberOfLines={2}>
            {title}
          </Text>
          <Text fontSize="$1" color="$textMuted">
            {facts.join(' · ')}
          </Text>
        </YStack>
        {content ? <ChevronRight size="$icon.standard" color="$textMuted" /> : null}
      </XStack>
    </CardButton>
  );
}
