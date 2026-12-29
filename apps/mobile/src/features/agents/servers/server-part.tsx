import { t } from '@lingui/core/macro';
import type { AgentMcpTool, AgentProvider } from '@tsynapse/api';
import { Badge, Group, SwitchRow, Text, withoutPicture } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { CommandToCopy } from '@/components/copy-button';
import { PlainText } from '@/components/plain-text-view';

import { ServerLogin } from './server-login';
import type { ShownServer } from './server-queries';
import { canLogInHere, helpFor, isChoice, loginCommand, whereItIs } from './server-words';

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
  readonly server: ShownServer;
  readonly onChoose: (name: string, enabled: boolean) => void;
  readonly place: AgentProvider;
  readonly computer: string;
};

export function ServerPart({ server, onChoose, place, computer }: ServerPartProps) {
  const { hint, saving = false } = switchState(server.unsaved, server.waits);
  const help = helpFor(server, place.name);
  const command = loginCommand(server, place.name);
  return (
    <YStack gap="$3">
      {isChoice(server) ? (
        <Group>
          <SwitchRow
            label={t`New sessions get it`}
            icon={withoutPicture('the only switch of its server')}
            hint={hint}
            value={server.enabled}
            saving={saving}
            onChange={(enabled) => onChoose(server.name, enabled)}
          />
        </Group>
      ) : null}
      {canLogInHere(server) ? <ServerLogin name={server.name} place={place} /> : null}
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
