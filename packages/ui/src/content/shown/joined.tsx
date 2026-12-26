import { useDirection } from '@tamagui/use-direction';
import { Children, isValidElement, type ComponentProps, type ReactNode } from 'react';
import { XGroup } from 'tamagui';

type JoinedProps = Pick<ComponentProps<typeof XGroup>, 'onLayout' | 'self' | 'shrink' | 'width'> & {
  readonly label: string;
  readonly stacked?: boolean;
  readonly children: ReactNode;
};

function placeOf(index: number, last: number, isMirrored: boolean) {
  if (!isMirrored || last === 0) return undefined;
  if (index === 0) return 'last';
  return index === last ? 'first' : undefined;
}

export function Joined({ label, stacked = false, children, ...layout }: JoinedProps) {
  const isMirrored = useDirection() === 'rtl' && !stacked;
  const parts = Children.toArray(children).filter(isValidElement);
  return (
    <XGroup
      {...layout}
      role="group"
      aria-label={label}
      orientation={stacked ? 'vertical' : 'horizontal'}
      rounded="$4"
      gap="$0.5"
    >
      {parts.map((part, index) => {
        const forcePlacement = placeOf(index, parts.length - 1, isMirrored);
        return (
          <XGroup.Item key={part.key} {...(forcePlacement ? { forcePlacement } : {})}>
            {part}
          </XGroup.Item>
        );
      })}
    </XGroup>
  );
}
