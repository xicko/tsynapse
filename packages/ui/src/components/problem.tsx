import type { ComponentProps } from 'react';

import { Text } from './text';

type Layout = Pick<
  ComponentProps<typeof Text>,
  | 'flex'
  | 'flexBasis'
  | 'grow'
  | 'id'
  | 'maxW'
  | 'numberOfLines'
  | 'pt'
  | 'px'
  | 'py'
  | 'ref'
  | 'select'
  | 'shrink'
  | 'text'
>;

type ProblemProps = Layout & {
  readonly children: string | undefined;
  readonly tone?: 'danger' | 'warning';
  readonly lasts?: boolean;
};

export function Problem({ children, tone = 'danger', lasts = false, ...layout }: ProblemProps) {
  if (!children) return null;
  return (
    <Text
      {...(lasts ? {} : { role: 'alert' })}
      fontSize="$2"
      color={tone === 'danger' ? '$dangerText' : '$warningText'}
      {...layout}
    >
      {children}
    </Text>
  );
}
