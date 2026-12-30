import { t } from '@lingui/core/macro';

import { ComputerMark } from '@/features/devices/computer-mark';
import { notAnswering, sessionTitle } from '@/features/terminals/tmux/tmux-text';
import { useOpenTmux } from '@/features/terminals/tmux/use-open-tmux';
import { openOnTab } from '@/navigation/places';
import { shortTime } from '@/time/format-time';

import { folderName, providerName } from '../names';
import { SlimRow } from '../slim-row';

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
    <SlimRow
      name={title}
      label={[t`Open in a terminal`, title, place, name, when].join(', ')}
      mark={<ComputerMark id={session.nodeId} moves={false} />}
      text={`${name} · ${place}`}
      when={when}
      onPress={() => void show()}
    />
  );
}
