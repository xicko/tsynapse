import type { AgentProject } from '@tsynapse/api';
import { Group, PlatformIcon, Row } from '@tsynapse/ui';
import { View } from 'tamagui';

import { openDevice } from '@/features/devices/use-device-menu';
import { shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { WorkDot } from './project-computers';
import { countOf } from './project-words';

type ProjectComputer = AgentProject['computers'][number];

function doingAt({ agents, atWork, updatedAt }: ProjectComputer, now: number): string {
  if (atWork > 0) return `${countOf(atWork, 'agent')} at work`;
  return `${countOf(agents, 'agent')}, none at work since ${shortTime(updatedAt, now)}`;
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
            problem={node?.connected === false ? 'Not connected' : undefined}
            leading={
              <View width={24} items="center">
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
