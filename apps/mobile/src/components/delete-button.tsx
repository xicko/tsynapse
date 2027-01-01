import { t } from '@lingui/core/macro';
import { Trash2 } from '@tamagui/lucide-icons';
import { Button, type ButtonProps } from '@tsynapse/ui';

import { WideButton } from './wide-button';

export type DeleteButtonProps = Omit<ButtonProps, 'look' | 'icon' | 'color' | 'children'> & {
  readonly children?: string;
  readonly wide?: boolean;
  readonly bare?: boolean;
};

export function DeleteButton({ children, wide = false, bare = false, ...rest }: DeleteButtonProps) {
  const Shape = wide ? WideButton : Button;
  return (
    <Shape look="outline" color="$dangerText" {...(bare ? {} : { icon: Trash2 })} {...rest}>
      {children ?? t`Delete`}
    </Shape>
  );
}
