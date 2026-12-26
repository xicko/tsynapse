import { Monitor } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';

import type { PageComputer } from './page-computers';

type PageComputerRowsProps = {
  readonly computers: readonly PageComputer[];
  readonly onChoose: (computer: PageComputer) => void;
};

export function PageComputerRows({ computers, onChoose }: PageComputerRowsProps) {
  return (
    <Group>
      {computers.map((computer) => (
        <Row
          key={computer.id}
          title={computer.name}
          detail={computer.online ? 'A message there opens it' : 'Off now, the message waits a day'}
          icon={Monitor}
          onPress={() => onChoose(computer)}
        />
      ))}
    </Group>
  );
}
