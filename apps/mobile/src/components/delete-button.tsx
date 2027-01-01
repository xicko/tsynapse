import { t } from '@lingui/core/macro';
import { Trash2 } from '@tamagui/lucide-icons';
import { Button, type ButtonProps } from '@tsynapse/ui';

import { WideButton } from './wide-button';

type DeleteButtonProps = Omit<ButtonProps, 'look' | 'icon' | 'color' | 'children'> & {
  readonly children?: string;
  readonly wide?: boolean;
};

export function DeleteButton({ children, wide = false, ...rest }: DeleteButtonProps) {
  const Shape = wide ? WideButton : Button;
  return (
    <Shape look="outline" icon={Trash2} color="$dangerText" {...rest}>
      {children ?? t`Delete`}
    </Shape>
  );
}
