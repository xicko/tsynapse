import { t } from '@lingui/core/macro';
import { Button, pictures, type ButtonProps } from '@tsynapse/ui';

type StopButtonProps = Pick<
  ButtonProps,
  'busy' | 'self' | 'flex' | 'flexBasis' | 'height' | 'onPress'
> & {
  readonly label: string;
};

export function StopButton({ label, ...rest }: StopButtonProps) {
  return (
    <Button look="outline" px="$3" icon={pictures.stop} aria-label={label} {...rest}>
      {t`Stop`}
    </Button>
  );
}
