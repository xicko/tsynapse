import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

import { useLiveRegion, type Telling } from './live-region';

type SpokenProps = Omit<ComponentProps<typeof YStack>, 'role' | 'aria-live'> & {
  readonly role: 'status' | 'alert';
  readonly 'aria-live'?: Telling;
  readonly onlyChanges?: boolean;
};

export function Spoken({ role, 'aria-live': live, onlyChanges = false, ...rest }: SpokenProps) {
  const telling = live ?? (role === 'alert' ? 'assertive' : 'polite');
  const region = useLiveRegion(telling, onlyChanges);
  return <YStack role={role} {...(live ? { 'aria-live': live } : {})} {...region} {...rest} />;
}
