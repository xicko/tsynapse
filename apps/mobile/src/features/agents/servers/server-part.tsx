import { t } from '@lingui/core/macro';
import type { AgentMcpServer, AgentMcpTool } from '@tsynapse/api';
import { Badge, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { CommandToCopy } from '@/components/copy-button';
import { PlainText } from '@/components/plain-text-view';

import { helpFor, loginCommand, whereItIs } from './server-words';

const mostLines = 3;

function Tool({ tool: { name, title, about, readOnly, destructive } }: { tool: AgentMcpTool }) {
  return (
    <YStack gap="$0.5">
      <XStack flexWrap="wrap" items="center" columnGap="$2" rowGap="$1">
        <PlainText fontSize="$3" fontWeight="500">
          {title ?? name}
        </PlainText>
        {destructive && !readOnly ? <Badge tone="warning">{t`Can delete`}</Badge> : null}
        {readOnly ? <Badge>{t`Only reads`}</Badge> : null}
      </XStack>
      {about ? (
        <PlainText fontSize="$2" color="$textMuted" numberOfLines={mostLines}>
          {about}
        </PlainText>
      ) : null}
    </YStack>
  );
}

type ServerPartProps = {
  readonly server: AgentMcpServer;
  readonly provider: string;
  readonly computer: string;
};

export function ServerPart({ server, provider, computer }: ServerPartProps) {
  const help = helpFor(server, provider);
  const command = loginCommand(server, provider);
  return (
    <YStack gap="$3">
      {help ? <Text fontSize="$2">{help}</Text> : null}
      {command ? <CommandToCopy command={command} /> : null}
      <PlainText fontSize="$2" color="$textMuted">
        {whereItIs(server, computer)}
      </PlainText>
      {server.tools.map((tool) => (
        <Tool key={tool.name} tool={tool} />
      ))}
      {server.moreTools > 0 ? (
        <Text fontSize="$2" color="$textMuted">
          {t`And ${server.moreTools} more tools.`}
        </Text>
      ) : null}
    </YStack>
  );
}
