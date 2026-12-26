import { styled, View } from 'tamagui';

import { focusRing, offLook, reachable } from '../components/pressable';
import { ToggleTrack } from '../components/toggle';
import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';

const SwitchFrame = styled(View, {
  tag: 'button',
  items: 'center',
  justify: 'center',
  width: '$8',
  height: '$8',
  p: 0,
  borderWidth: 0,
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: { ...focusRing, outlineOffset: 0 },
});

type SwitchProps = {
  readonly label: string;
  readonly value: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (value: boolean) => void;
};

export function Switch({ label, value, busy = false, disabled = false, onChange }: SwitchProps) {
  return (
    <SwitchFrame
      {...reachable}
      role="switch"
      aria-label={label}
      aria-checked={value}
      aria-disabled={disabled}
      aria-busy={busy}
      disabled={disabled}
      {...offLook(disabled)}
      onPress={disabled ? undefined : () => onChange(!value)}
    >
      <ToggleTrack on={value} busy={busy} />
    </SwitchFrame>
  );
}
