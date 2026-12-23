import { ChoiceGroup } from '@tsynapse/ui';

import { mayReachComputers } from './transfers/straight-to-computer';
import type { Computer } from './use-computers';

const everyDevice = '';

export function goesStraight(computer: Computer | undefined): boolean {
  return computer !== undefined && computer.connected && mayReachComputers();
}

function hintFor(computer: Computer | undefined): string {
  if (!computer) return 'The hub keeps it, and every device can download it.';
  const { name, connected } = computer;
  if (!connected) {
    return `${name} is not connected. The hub keeps the file for it until it is back.`;
  }
  return goesStraight(computer)
    ? `It goes straight to ${name}, or through the hub if that fails.`
    : `It goes to ${name} through the hub.`;
}

type SendToProps = {
  readonly computers: readonly Computer[];
  readonly selected: Computer | undefined;
  readonly onSelect: (computerId: string | undefined) => void;
};

export function SendTo({ computers, selected, onSelect }: SendToProps) {
  if (computers.length === 0) return null;
  return (
    <ChoiceGroup
      label="Send to"
      choices={[
        { value: everyDevice, label: 'Every device' },
        ...computers.map(({ id, name }) => ({ value: id, label: name })),
      ]}
      selected={selected?.id ?? everyDevice}
      onSelect={(value) => onSelect(value || undefined)}
      hint={hintFor(selected)}
    />
  );
}
