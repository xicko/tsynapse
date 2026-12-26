import type { ComponentProps } from 'react';
import type { Text } from 'tamagui';

export type NameProps = Pick<
  ComponentProps<typeof Text>,
  'color' | 'fontSize' | 'fontWeight' | 'text'
> & { readonly children: string; readonly lines?: number | undefined };
