import { t } from '@lingui/core/macro';
import { Badge, endGoesBelow, oneLineOrTwo, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { ComputerMark } from '@/features/devices/computer-mark';
import { notAnswering, sessionTitle } from '@/features/terminals/tmux/tmux-text';
import { useOpenTmux } from '@/features/terminals/tmux/use-open-tmux';
import { openOnTab } from '@/navigation/places';
import { shortTime } from '@/time/format-time';

import { CardButton } from '../card-button';
import { folderName, providerName } from '../names';

import { nameOfTmuxAgent, type TmuxAgent } from './tmux-agents';

type TmuxAgentCardProps = {
  readonly item: TmuxAgent;
  readonly computer: string;
  readonly now: number;
};

export function TmuxAgentCard({ item, computer, now }: TmuxAgentCardProps) {
  const { open } = useOpenTmux();
  const { session, windowId, agent } = item;
  const provider = providerName(agent.name);
  const title = nameOfTmuxAgent(item);
  const place = [computer, agent.directory ? folderName(agent.directory) : '', provider]
    .filter(Boolean)
    .join(' · ');
  const when = session.isSilent ? notAnswering : shortTime(session.activeAt, now);
  const name = `tmux ${sessionTitle(session)}`;

  const show = async () => {
    const id = await open({ session, windowId });
    if (id !== undefined) openOnTab({ pathname: '/terminal', params: { id } });
  };

  return (
    <CardButton
      label={[t`Open in a terminal`, title, place, name, when].join(', ')}
      onPress={() => void show()}
    >
      <XStack items="center" gap="$3">
        <ComputerMark id={session.nodeId} moves={false} />
        <YStack flex={1} minW={0} gap="$2">
          <XStack {...endGoesBelow} items="center" columnGap="$3">
            <YStack {...textBeforeAnEnd()}>
              <Badge>{name}</Badge>
            </YStack>
            <Text shrink={0} fontSize="$2" color="$textMuted">
              {when}
            </Text>
          </XStack>
          <Text fontWeight="600" numberOfLines={2}>
            {title}
          </Text>
        </YStack>
      </XStack>
      <Text fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
        {place}
      </Text>
    </CardButton>
  );
}
