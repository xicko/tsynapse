import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

import { useLiveRegion } from './live-region';

type SpokenProps = Omit<ComponentProps<typeof YStack>, 'role' | 'aria-live'> & {
  readonly role: 'status' | 'alert';
};

export function Spoken({ role, ...rest }: SpokenProps) {
  const region = useLiveRegion(role === 'alert' ? 'assertive' : 'polite');
  return <YStack role={role} {...region} {...rest} />;
}
