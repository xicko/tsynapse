import type { ITheme } from '@xterm/xterm';
import type { DOMImperativeFactory, DOMProps } from 'expo/dom';
import type { Ref } from 'react';

import type { Replay } from '../connection/notices';
import type { TerminalSize } from '../connection/terminal-connection';

import type { KeyModifiers, SpecialKey } from './key-sequence';

export type EmulatorSettings = {
  readonly theme: ITheme;
  readonly focusColor: string;
  readonly fontSize: number;
  readonly label: string;
  readonly touch: boolean;
  readonly screenReader: boolean;
};

export type EmulatorEvents = {
  readonly onReady: (size: TerminalSize) => void;
  readonly onResize: (size: TerminalSize) => void;
  readonly onInput: (text: string, typed: boolean) => void;
  readonly onBinary: (characters: string) => void;
  readonly onWritten: (stream: number, count: number) => void;
  readonly onSelection: (selected: boolean) => void;
  readonly onCopy: (text: string) => void;
  readonly onPaste: (text: string) => void;
  readonly onPicture: (address: string) => void;
  readonly onUnreadable: () => void;
  readonly onLink: (target: string) => void;
  readonly onTitle: (title: string) => void;
  readonly onLeave: () => void;
};

export type EmulatorCommand =
  | { readonly do: 'begin'; readonly stream: number; readonly replay: Replay }
  | { readonly do: 'write'; readonly stream: number; readonly base64: string }
  | { readonly do: 'press'; readonly key: SpecialKey; readonly modifiers: KeyModifiers }
  | { readonly do: 'insert' | 'paste'; readonly text: string }
  | { readonly do: 'copy' | 'focus' | 'blur' };

export interface EmulatorHandle extends DOMImperativeFactory {
  readonly run: DOMImperativeFactory[string];
}

export type EmulatorViewProps = EmulatorEvents & {
  readonly ref?: Ref<EmulatorHandle>;
  readonly settings: EmulatorSettings;
  readonly fillsWindow: boolean;
  readonly dom?: DOMProps;
};
