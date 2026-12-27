import { t } from '@lingui/core/macro';
import { ChoiceGroup } from '@tsynapse/ui';

import { inUseNow } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { FaceInChip } from '@/features/devices/face-in-chip';

import { mayReachComputers } from './transfers/straight-to-computer';
import { spanOf, type KeepSeconds } from './keep-for';
import type { ChosenFile } from './on-device/types';
import { everyDevice } from './use-chosen-target';
import type { FileTarget } from './use-recipients';

export function goesStraight(
  target: FileTarget | undefined,
  files: readonly ChosenFile[],
): boolean {
  if (!target?.connected) return false;
  if (target.way !== 'hub') return mayReachComputers();
  return target.fetchesStraight === true && files.every(({ canBeFetched }) => canBeFetched);
}

type Waiting = {
  readonly straight: boolean;
  readonly keepSeconds: KeepSeconds;
  readonly undeliveredSeconds: number | undefined;
};

function awayHint(name: string, { keepSeconds, undeliveredSeconds }: Waiting): string {
  if (keepSeconds === undefined) {
    return t`${name} is not connected. The hub keeps the file for it until it is back.`;
  }
  const kept = spanOf(keepSeconds);
  if (undeliveredSeconds === undefined) {
    return t`${name} is not connected. The hub keeps the file for it until it is back, for at most ${kept}.`;
  }
  const longest = spanOf(Math.max(keepSeconds, undeliveredSeconds));
  return t`${name} is not connected. The hub keeps the file for it until it is back, for at most ${longest}, and then for ${kept} more.`;
}

function hintFor(target: FileTarget | undefined, waiting: Waiting): string {
  if (!target) return t`The hub keeps it, and every device can download it.`;
  const { name, connected, way } = target;
  if (!connected) return awayHint(name, waiting);
  if (waiting.straight) return t`It goes straight to ${name}, or through the hub if that fails.`;
  return way === 'hub'
    ? t`${name} fetches it from the hub by itself.`
    : t`It goes to ${name} through the hub.`;
}

export function keepQuestion(
  target: FileTarget | undefined,
  { straight, undeliveredSeconds }: Waiting,
) {
  if (straight) return t`If it goes through the hub, delete it there after`;
  if (!target || undeliveredSeconds === undefined) return t`Delete from the hub after`;
  return t`When ${{ name: target.name }} has it, delete it from the hub after`;
}

type SendToProps = {
  readonly targets: readonly FileTarget[];
  readonly selected: FileTarget | undefined;
  readonly choice: string | undefined;
  readonly inUse: readonly string[];
  readonly firstIds: readonly string[];
  readonly waiting: Waiting;
  readonly onSelect: (targetId: string) => void;
};

export function SendTo({
  targets,
  selected,
  choice,
  inUse,
  firstIds,
  waiting,
  onSelect,
}: SendToProps) {
  const { data: devices } = useDevices();
  if (targets.length === 0 && choice !== undefined) return null;
  const choices = [
    { value: everyDevice, label: t`Every device` },
    ...targets.map(({ id, name }) => ({
      value: id,
      label: inUse.includes(id) ? `${name} · ${inUseNow}` : name,
      icon: <FaceInChip device={devices?.find((device) => device.id === id)} />,
    })),
  ];
  const isFirst = ({ value }: { readonly value: string }) => firstIds.includes(value);
  return (
    <ChoiceGroup
      label={t`Send to`}
      choices={[...choices.filter(isFirst), ...choices.filter((choice) => !isFirst(choice))]}
      selected={choice}
      onSelect={onSelect}
      hint={choice === undefined ? t`Looking for your other devices…` : hintFor(selected, waiting)}
    />
  );
}
