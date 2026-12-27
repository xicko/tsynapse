import { confirm, SwitchRow, type OnInfo, type PictureName } from '@tsynapse/ui';

import { useDesktopAction } from './use-desktop-action';

type DesktopSwitchProps = {
  readonly label: string;
  readonly icon: PictureName;
  readonly hint?: string | undefined;
  readonly value: boolean;
  readonly change: (on: boolean) => Promise<void>;
  readonly offQuestion?: Omit<Parameters<typeof confirm>[0], 'because'> | undefined;
  readonly onInfo?: OnInfo;
};

export function DesktopSwitch({
  label,
  icon,
  hint,
  value,
  change,
  offQuestion,
  onInfo,
}: DesktopSwitchProps) {
  const { busy, run } = useDesktopAction(label);
  const turn = async (on: boolean) => {
    if (!on && offQuestion && !(await confirm({ ...offQuestion, because: 'lost' }))) return;
    run(() => change(on));
  };
  return (
    <SwitchRow
      label={label}
      icon={icon}
      hint={hint}
      value={value}
      saving={busy}
      onInfo={onInfo}
      onChange={(on) => void turn(on)}
    />
  );
}
