import { ChoiceGroup } from '@tsynapse/ui';

import { mayReachComputers } from './transfers/straight-to-computer';
import { spanOf, type KeepSeconds } from './keep-for';
import type { Computer } from './use-computers';

const everyDevice = '';

export function goesStraight(computer: Computer | undefined): boolean {
  return computer !== undefined && computer.connected && mayReachComputers();
}

function hintFor(computer: Computer | undefined, keepSeconds: KeepSeconds): string {
  if (!computer) return 'The hub keeps it, and every device can download it.';
  const { name, connected } = computer;
  if (!connected) {
    const span = spanOf(keepSeconds);
    const limit = span ? `, for at most ${span}` : '';
    return `${name} is not connected. The hub keeps the file for it until it is back${limit}.`;
  }
  return goesStraight(computer)
    ? `It goes straight to ${name}, or through the hub if that fails.`
    : `It goes to ${name} through the hub.`;
}

type SendToProps = {
  readonly computers: readonly Computer[];
  readonly selected: Computer | undefined;
  readonly keepSeconds: KeepSeconds;
  readonly onSelect: (computerId: string | undefined) => void;
};

export function SendTo({ computers, selected, keepSeconds, onSelect }: SendToProps) {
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
      hint={hintFor(selected, keepSeconds)}
    />
  );
}
