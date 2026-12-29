import { t } from '@lingui/core/macro';
import { Button, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { PlainText } from '@/components/plain-text-view';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';
import { useItemsOf } from '@/queries/items-of';

import { askToOpen } from '../text/answer/ask-to-open';

import type { Help } from './branch-words';

function TerminalButton({ nodeId }: { readonly nodeId: string }) {
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { openOn, openingOn } = useNewTerminal();
  const host = hostsOf(nodes).find(({ node }) => node.id === nodeId);
  if (!host || host.obstacle) return null;
  return (
    <Button look="outline" busy={openingOn === nodeId} onPress={() => void openOn(host.node)}>
      {t`Open a terminal`}
    </Button>
  );
}

type GitHubHelpProps = {
  readonly help: Help;
  readonly nodeId: string;
  readonly centered?: boolean;
};

export function GitHubHelp({ help, nodeId, centered = false }: GitHubHelpProps) {
  const { text, command, link } = help;
  const place = centered ? 'center' : 'flex-start';
  return (
    <YStack gap="$2" pt="$1" items={place}>
      <Text fontSize="$2" color="$textMuted" {...(centered ? { text: 'center' } : {})}>
        {text}
      </Text>
      {command ? (
        <PlainText code fontSize="$2">
          {command}
        </PlainText>
      ) : null}
      {command || link ? (
        <XStack gap="$2" flexWrap="wrap" justify={place}>
          {command ? (
            <Button look="outline" onPress={() => void copyText(command, t`Command`)}>
              {t`Copy the command`}
            </Button>
          ) : null}
          {link ? (
            <Button look="outline" onPress={() => void askToOpen(link)}>
              {t`How to install it`}
            </Button>
          ) : null}
          <TerminalButton nodeId={nodeId} />
        </XStack>
      ) : null}
    </YStack>
  );
}
