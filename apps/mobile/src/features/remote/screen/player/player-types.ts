import type { DOMImperativeFactory, DOMProps } from 'expo/dom';
import type { Ref } from 'react';

export type PlayerCommand =
  | { readonly do: 'show'; readonly bytes: Uint8Array }
  | { readonly do: 'read'; readonly base64: string }
  | { readonly do: 'focus' | 'blur' };

export type PlayerHandle = DOMImperativeFactory & {
  readonly run: (command: PlayerCommand) => void;
};

export const isPlayerCommand = (value: unknown): value is PlayerCommand =>
  typeof value === 'object' && value !== null && 'do' in value;

export type PlayerViewEvents = {
  readonly onReady: () => void;
  readonly onShown: () => void;
  readonly onFresh: () => void;
  readonly onSlow: () => void;
  readonly onUnable: () => void;
  readonly onFit: (pixels: number) => void;
  readonly onMessage: (base64: string) => void;
};

export type PlayerSettings = {
  readonly label: string;
  readonly focusColor: string;
  readonly touch: boolean;
  readonly corner: number;
};

export type PlayerViewProps = PlayerViewEvents & {
  readonly ref?: Ref<PlayerHandle>;
  readonly settings: PlayerSettings;
  readonly fillsWindow: boolean;
  readonly dom?: DOMProps;
};
