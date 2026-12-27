import { plural, t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { Group, PlatformIcon, Row } from '@tsynapse/ui';
import { View } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { openDevice } from '@/features/devices/open-device';
import { timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { useComputers } from '../use-computers';

import { WorkDot } from './project-computers';

type ProjectComputer = AgentProject['computers'][number];

function doingAt({ agents, atWork, updatedAt }: ProjectComputer, now: number): string {
  if (atWork > 0) return plural(atWork, { one: '# agent at work', other: '# agents at work' });
  const ago = timeAgo(updatedAt, now);
  return plural(agents, {
    one: `# agent, last at work ${ago}`,
    other: `# agents, last at work ${ago}`,
  });
}

export function ProjectComputerRows({ computers }: Pick<AgentProject, 'computers'>) {
  const now = useNow();
  const known = useComputers();
  return (
    <Group>
      {computers.map((computer) => {
        const node = known.get(computer.nodeId);
        const folders = computer.folders.map(revealHidden).join('\n');
        return (
          <Row
            key={computer.nodeId}
            title={known.nameOf(computer.nodeId)}
            detail={`${doingAt(computer, now)}\n${folders}`}
            problem={node?.connected === false ? t`Not connected` : undefined}
            leading={
              <View width="$5" items="center">
                {node ? (
                  <PlatformIcon platform={node.os} />
                ) : (
                  <WorkDot isAtWork={computer.atWork > 0} />
                )}
              </View>
            }
            onPress={() => openDevice({ id: computer.nodeId })}
          />
        );
      })}
    </Group>
  );
}
