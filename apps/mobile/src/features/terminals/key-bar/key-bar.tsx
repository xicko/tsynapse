import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  ClipboardCopy,
  ClipboardPaste,
  KeyboardOff,
} from '@tamagui/lucide-icons';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { useStore } from 'zustand';

import type { SpecialKey } from '../emulator/key-sequence';

import { pressModifier, type HoldsStore } from './holds';
import { KeyButton, ModifierButton } from './key-button';
import { KeyRow } from './key-row';

const arrows = [
  { key: 'left', label: 'Left arrow', icon: ArrowLeft },
  { key: 'down', label: 'Down arrow', icon: ArrowDown },
  { key: 'up', label: 'Up arrow', icon: ArrowUp },
  { key: 'right', label: 'Right arrow', icon: ArrowRight },
] as const;

const jumps = [
  { key: 'home', label: 'Home', caption: 'Home' },
  { key: 'end', label: 'End', caption: 'End' },
  { key: 'pageUp', label: 'Page up', caption: 'PgUp' },
  { key: 'pageDown', label: 'Page down', caption: 'PgDn' },
] as const;

const symbols = [
  ['|', 'Pipe'],
  ['/', 'Slash'],
  ['-', 'Hyphen'],
  ['~', 'Tilde'],
  ['_', 'Underscore'],
  ['.', 'Period'],
  [':', 'Colon'],
  ['*', 'Asterisk'],
  ['$', 'Dollar'],
  ['&', 'Ampersand'],
  ['>', 'Greater than'],
  ['<', 'Less than'],
  ['"', 'Double quote'],
  ["'", 'Single quote'],
  ['`', 'Backtick'],
  ['\\', 'Backslash'],
  ['=', 'Equals'],
  ['+', 'Plus'],
  ['!', 'Exclamation mark'],
  ['?', 'Question mark'],
  ['#', 'Hash'],
  ['%', 'Percent'],
  ['^', 'Caret'],
  ['@', 'At sign'],
  [';', 'Semicolon'],
  ['(', 'Open parenthesis'],
  [')', 'Close parenthesis'],
  ['[', 'Open bracket'],
  [']', 'Close bracket'],
  ['{', 'Open brace'],
  ['}', 'Close brace'],
] as const;

type KeyBarProps = {
  readonly holds: HoldsStore;
  readonly onKey: (key: SpecialKey, shift?: boolean) => void;
  readonly onSymbol: (symbol: string) => void;
  readonly onPaste?: (() => void) | undefined;
  readonly onCopy?: (() => void) | undefined;
  readonly onHideKeyboard?: (() => void) | undefined;
};

export function KeyBar({ holds, onKey, onSymbol, onPaste, onCopy, onHideKeyboard }: KeyBarProps) {
  const ctrl = useStore(holds, (state) => state.ctrl);
  const alt = useStore(holds, (state) => state.alt);
  return (
    <Toolbar
      label="Terminal keys"
      flexDirection="column"
      items="stretch"
      p="$1"
      bg="$background"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <KeyRow label="Control keys">
        <KeyButton label="Escape" caption="Esc" onPress={() => onKey('escape')} />
        <KeyButton label="Tab" caption="Tab" onPress={() => onKey('tab')} />
        <ModifierButton
          label="Control"
          caption="Ctrl"
          hold={ctrl}
          onPress={() => pressModifier(holds, 'ctrl')}
        />
        <ModifierButton
          label="Alt"
          caption="Alt"
          hold={alt}
          onPress={() => pressModifier(holds, 'alt')}
        />
        {arrows.map(({ key, ...arrow }) => (
          <KeyButton key={key} {...arrow} repeats onPress={() => onKey(key)} />
        ))}
      </KeyRow>
      <KeyRow
        label="Symbols"
        before={
          <>
            {onCopy ? (
              <KeyButton label="Copy" icon={ClipboardCopy} grows={false} onPress={onCopy} />
            ) : null}
            {onPaste ? (
              <KeyButton label="Paste" icon={ClipboardPaste} grows={false} onPress={onPaste} />
            ) : null}
          </>
        }
        after={
          onHideKeyboard ? (
            <KeyButton
              label="Hide keyboard"
              icon={KeyboardOff}
              grows={false}
              onPress={onHideKeyboard}
            />
          ) : null
        }
      >
        {symbols.map(([symbol, label]) => (
          <KeyButton key={symbol} label={label} caption={symbol} onPress={() => onSymbol(symbol)} />
        ))}
        <KeyButton label="Shift Tab" caption="⇧Tab" onPress={() => onKey('tab', true)} />
        {jumps.map(({ key, ...jump }) => (
          <KeyButton
            key={key}
            {...jump}
            repeats={key.startsWith('page')}
            onPress={() => onKey(key)}
          />
        ))}
      </KeyRow>
    </Toolbar>
  );
}
