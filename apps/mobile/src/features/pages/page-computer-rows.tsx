import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';

import { inUseNow } from '@/features/devices/device-facts';
import { useInUseFirst } from '@/features/devices/use-in-use-first';

import type { PageComputer } from './page-computers';

type PageComputerRowsProps = {
  readonly computers: readonly PageComputer[];
  readonly onChoose: (computer: PageComputer) => void;
};

export function PageComputerRows({ computers, onChoose }: PageComputerRowsProps) {
  const { inUse, inOrder } = useInUseFirst(computers);
  const detailOf = ({ id, online }: PageComputer) => {
    if (!online) return t`Off now, the message waits a day`;
    return inUse.includes(id) ? t`${inUseNow}, a message opens it` : t`A message there opens it`;
  };
  return (
    <Group>
      {inOrder.map((computer) => (
        <Row
          key={computer.id}
          title={computer.name}
          detail={detailOf(computer)}
          icon="computer"
          onPress={() => onChoose(computer)}
        />
      ))}
    </Group>
  );
}
