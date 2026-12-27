import type { TextProps } from './text';

export type NameProps = Pick<
  TextProps,
  'color' | 'fontSize' | 'fontWeight' | 'letterSpacing' | 'lineHeight' | 'role' | 'text'
> & { readonly children: string; readonly lines?: number | undefined };
