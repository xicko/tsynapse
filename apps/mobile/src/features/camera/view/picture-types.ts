import type { DOMImperativeFactory, DOMProps } from 'expo/dom';
import type { Ref } from 'react';

export type PictureCommand =
  | { readonly do: 'show'; readonly bytes: Uint8Array }
  | { readonly do: 'read'; readonly base64: string }
  | { readonly do: 'clear' };

export type PictureHandle = DOMImperativeFactory & {
  readonly run?: (command: PictureCommand) => void;
};

export const isPictureCommand = (value: unknown): value is PictureCommand =>
  typeof value === 'object' && value !== null && 'do' in value;

export type PictureViewProps = {
  readonly ref?: Ref<PictureHandle>;
  readonly label: string;
  readonly ground: string;
  readonly corner: number;
  readonly left: number;
  readonly fillsWindow: boolean;
  readonly onFit: (pixels: number) => void;
  readonly dom?: DOMProps;
};
