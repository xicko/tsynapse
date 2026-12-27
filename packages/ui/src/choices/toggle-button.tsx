import { Platform } from 'react-native';

import { Button, upToTwoLines, type ButtonProps } from '../components/button';

const pressedOrNot = (value: boolean): object =>
  Platform.OS === 'web'
    ? { 'aria-pressed': value }
    : { role: undefined, accessibilityRole: 'togglebutton', 'aria-checked': value };

type ToggleButtonProps = Pick<ButtonProps, 'icon' | 'busy' | 'disabled' | 'px'> & {
  readonly label: string;
  readonly name?: string;
  readonly value: boolean;
  readonly onChange: (value: boolean) => void;
};

export function ToggleButton({
  label,
  name = label,
  value,
  px = '$3',
  onChange,
  ...button
}: ToggleButtonProps) {
  return (
    <Button
      {...button}
      {...pressedOrNot(value)}
      aria-label={name}
      look={value ? 'selected' : 'secondary'}
      height="auto"
      minH="$8"
      maxW="100%"
      px={px}
      textProps={upToTwoLines}
      onPress={() => onChange(!value)}
    >
      {label}
    </Button>
  );
}
