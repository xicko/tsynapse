import type { ComponentProps } from 'react';
import type { Text } from 'tamagui';

export type NameProps = Pick<
  ComponentProps<typeof Text>,
  'color' | 'fontSize' | 'fontWeight' | 'letterSpacing' | 'lineHeight' | 'role' | 'text'
> & { readonly children: string; readonly lines?: number | undefined };
