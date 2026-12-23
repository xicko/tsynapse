import { ChoiceGroup } from '@tsynapse/ui';

import { mayReachComputers } from './transfers/straight-to-computer';
import { spanOf, type KeepSeconds } from './keep-for';
import type { Computer } from './use-computers';

const everyDevice = '';

export function goesStraight(computer: Computer | undefined): boolean {
  return computer !== undefined && computer.connected && mayReachComputers();
}

type Waiting = {
  readonly keepSeconds: KeepSeconds;
  readonly undeliveredSeconds: number | undefined;
};

function limitOf({ keepSeconds, undeliveredSeconds }: Waiting): string {
  if (keepSeconds === undefined) return '';
  const kept = spanOf(keepSeconds);
  if (undeliveredSeconds === undefined) return `, for at most ${kept}`;
  const longest = spanOf(Math.max(keepSeconds, undeliveredSeconds));
  return `, for at most ${longest}, and then for ${kept} more`;
}

function hintFor(computer: Computer | undefined, waiting: Waiting): string {
  if (!computer) return 'The hub keeps it, and every device can download it.';
  const { name, connected } = computer;
  if (!connected) {
    return `${name} is not connected. The hub keeps the file for it until it is back${limitOf(waiting)}.`;
  }
  return goesStraight(computer)
    ? `It goes straight to ${name}, or through the hub if that fails.`
    : `It goes to ${name} through the hub.`;
}

export function keepQuestion(computer: Computer | undefined, { undeliveredSeconds }: Waiting) {
  if (goesStraight(computer)) return 'If it goes through the hub, delete it there after';
  if (!computer || undeliveredSeconds === undefined) return 'Delete from the hub after';
  return `When ${computer.name} has it, delete it from the hub after`;
}

type SendToProps = {
  readonly computers: readonly Computer[];
  readonly selected: Computer | undefined;
  readonly firstId: string | undefined;
  readonly waiting: Waiting;
  readonly onSelect: (computerId: string | undefined) => void;
};

export function SendTo({ computers, selected, firstId, waiting, onSelect }: SendToProps) {
  if (computers.length === 0) return null;
  const choices = [
    { value: everyDevice, label: 'Every device' },
    ...computers.map(({ id, name }) => ({ value: id, label: name })),
  ];
  const isFirst = ({ value }: { readonly value: string }) => value === firstId;
  return (
    <ChoiceGroup
      label="Send to"
      choices={[...choices.filter(isFirst), ...choices.filter((choice) => !isFirst(choice))]}
      selected={selected?.id ?? everyDevice}
      onSelect={(value) => onSelect(value || undefined)}
      hint={hintFor(selected, waiting)}
    />
  );
}
