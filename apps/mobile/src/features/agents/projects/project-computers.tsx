import { plural, t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { Text, textBeforeAnEnd } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { ComputerMark } from '@/features/devices/computer-mark';

import { inAList } from '@/sentences/in-a-list';

import type { Computers } from '../use-computers';

type ProjectComputer = AgentProject['computers'][number];

type NamedComputer = { readonly name: string; readonly isAtWork: boolean; readonly nodeId: string };

export function namedComputers(
  computers: readonly ProjectComputer[],
  { nameOf }: Computers,
): readonly NamedComputer[] {
  return computers.map(({ nodeId, atWork }) => ({
    nodeId,
    name: nameOf(nodeId),
    isAtWork: atWork > 0,
  }));
}

export function computersText(computers: readonly NamedComputer[]): string {
  const names = (atWork: boolean) =>
    computers.filter(({ isAtWork }) => isAtWork === atWork).map(({ name }) => name);
  const [busy, resting] = [names(true).join(', '), names(false).join(', ')];
  return [busy && t`at work on ${busy}`, resting && t`idle on ${resting}`]
    .filter(Boolean)
    .join(', ');
}

type PlacesProps = { readonly computers: readonly NamedComputer[]; readonly agents: number };

export function ProjectPlaces({ computers, agents }: PlacesProps) {
  const shared = { fontSize: '$1', color: '$textFaint', numberOfLines: 1 } as const;
  return (
    <XStack minW={0}>
      <Text {...shared} shrink={1} minW={0}>
        {inAList(computers.map(({ name }) => name))}
      </Text>
      {agents > 1 ? (
        <Text {...shared} shrink={0}>
          {`, ${plural(agents, { one: '# agent', other: '# agents' })}`}
        </Text>
      ) : null}
    </XStack>
  );
}

export function WorkDot({ isAtWork }: { readonly isAtWork: boolean }) {
  return (
    <View
      width="$2"
      height="$2"
      rounded="$round"
      borderWidth="$line.fine"
      borderColor={isAtWork ? '$infoText' : '$borderStrong'}
      bg={isAtWork ? '$infoText' : 'transparent'}
    />
  );
}

type ProjectComputersProps = {
  readonly computers: readonly NamedComputer[];
  readonly most?: number;
  readonly areNamed?: boolean;
};

export function ProjectComputers({ computers, most = 4, areNamed = true }: ProjectComputersProps) {
  const shown = computers.length > most ? computers.slice(0, most - 1) : computers;
  const hidden = computers.length - shown.length;
  return (
    <XStack {...textBeforeAnEnd()} flexWrap="wrap" columnGap="$3" rowGap="$1" items="center">
      {shown.map(({ nodeId, name, isAtWork }) => (
        <XStack key={nodeId} items="center" gap="$1.5" maxW="100%">
          <ComputerMark id={nodeId} place="line" isAtWork={isAtWork} moves={isAtWork} />
          <WorkDot isAtWork={isAtWork} />
          {areNamed ? (
            <Text
              shrink={1}
              fontSize="$2"
              fontWeight={isAtWork ? '500' : '400'}
              color={isAtWork ? '$color' : '$textMuted'}
              numberOfLines={1}
            >
              {name}
            </Text>
          ) : null}
        </XStack>
      ))}
      {hidden > 0 ? (
        <Text fontSize="$2" color="$textMuted">
          {`+${hidden}`}
        </Text>
      ) : null}
    </XStack>
  );
}
