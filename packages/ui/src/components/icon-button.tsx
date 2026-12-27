import type { X } from '@tamagui/lucide-icons';

import { Button, type ButtonProps } from './button';

const usualSide = 44;
const largeSide = 48;

type IconButtonProps = Omit<ButtonProps, 'aria-label' | 'children' | 'color' | 'icon' | 'size'> & {
  readonly label: string;
  readonly icon: typeof X;
  readonly iconSize?: '$icon.small' | '$icon.standard' | '$icon.large';
  readonly iconColor?: '$textMuted' | '$dangerText';
  readonly large?: boolean;
};

export function IconButton({
  label,
  icon: Icon,
  iconSize = '$icon.large',
  iconColor,
  large = false,
  look = 'ghost',
  ...rest
}: IconButtonProps) {
  const side = large ? largeSide : usualSide;
  return (
    <Button
      look={look}
      width={side}
      height={side}
      p={0}
      aria-label={label}
      icon={<Icon size={iconSize} {...(iconColor ? { color: iconColor } : {})} />}
      {...rest}
    />
  );
}
