import { Button, type ButtonProps } from '@tsynapse/ui';

const growsWithItsWords = {
  justify: 'flex-start',
  height: 'auto',
  minH: '$true',
  py: '$1',
  textProps: { numberOfLines: 2, whiteSpace: 'normal' },
} as const;

type WideButtonProps = Omit<ButtonProps, 'textProps' | 'height' | 'justify'>;

export function WideButton(props: WideButtonProps) {
  return <Button look="outline" {...growsWithItsWords} {...props} />;
}
