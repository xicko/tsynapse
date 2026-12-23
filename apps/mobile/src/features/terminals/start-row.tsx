import { FolderOpen } from '@tamagui/lucide-icons';
import { Card, PlatformIcon } from '@tsynapse/ui';
import { Button, Spinner, Text, XStack, YStack } from 'tamagui';

import { computerName } from '@/features/agents/names';
import { PlainText } from '@/features/agents/text/plain-text-view';

import type { Host, Obstacle } from './hosts';

type UnusableHostProps = Pick<Host, 'node'> & { readonly obstacle: Obstacle };

function UnusableHost({ node, obstacle }: UnusableHostProps) {
  return (
    <Card p="$3">
      <XStack gap="$3" items="center">
        <PlatformIcon platform={node.os} />
        <YStack flex={1} minW={0}>
          <Text fontWeight="600" color="$color10" numberOfLines={1}>
            {computerName(node)}
          </Text>
          <Text fontSize="$2" fontWeight="500" color="$orange9">
            {obstacle.title}
          </Text>
        </YStack>
      </XStack>
      <PlainText fontSize="$2" color="$color10">
        {obstacle.help}
      </PlainText>
    </Card>
  );
}

type StartRowProps = {
  readonly host: Host;
  readonly busy: boolean;
  readonly onOpen: () => void;
  readonly onChooseFolder: () => void;
};

export function StartRow({ host, busy, onOpen, onChooseFolder }: StartRowProps) {
  const { node, obstacle } = host;
  if (obstacle) return <UnusableHost node={node} obstacle={obstacle} />;
  const name = computerName(node);
  return (
    <XStack gap="$2">
      <Button
        flex={1}
        minW={0}
        height="auto"
        minH={52}
        px="$3"
        justify="flex-start"
        icon={
          busy ? (
            <Spinner size="small" color="$color" />
          ) : (
            <PlatformIcon platform={node.os} size={22} />
          )
        }
        aria-label={`Open a terminal on ${name}`}
        aria-busy={busy}
        onPress={onOpen}
      >
        <Button.Text flex={1} text="left" numberOfLines={1}>
          {busy ? `Opening on ${name}…` : name}
        </Button.Text>
      </Button>
      <Button
        width={52}
        height="auto"
        minH={52}
        p={0}
        icon={FolderOpen}
        aria-label={`Open in a folder on ${name}`}
        onPress={onChooseFolder}
      />
    </XStack>
  );
}
