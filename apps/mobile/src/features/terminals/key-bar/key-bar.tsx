import { t } from '@lingui/core/macro';
import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Copy,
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
  { key: 'left', label: t`Left arrow`, icon: ArrowLeft },
  { key: 'down', label: t`Down arrow`, icon: ArrowDown },
  { key: 'up', label: t`Up arrow`, icon: ArrowUp },
  { key: 'right', label: t`Right arrow`, icon: ArrowRight },
] as const;

const jumps = [
  { key: 'home', label: 'Home', caption: 'Home' },
  { key: 'end', label: 'End', caption: 'End' },
  { key: 'pageUp', label: t`Page up`, caption: 'PgUp' },
  { key: 'pageDown', label: t`Page down`, caption: 'PgDn' },
] as const;

const symbols = [
  ['|', t`Pipe`],
  ['/', t`Slash`],
  ['-', t`Hyphen`],
  ['~', t`Tilde`],
  ['_', t`Underscore`],
  ['.', t`Period`],
  [':', t`Colon`],
  ['*', t`Asterisk`],
  ['$', t`Dollar`],
  ['&', t`Ampersand`],
  ['>', t`Greater than`],
  ['<', t`Less than`],
  ['"', t`Double quote`],
  ["'", t`Single quote`],
  ['`', t`Backtick`],
  ['\\', t`Backslash`],
  ['=', t`Equals`],
  ['+', t({ message: 'Plus', context: 'the sign +' })],
  ['!', t`Exclamation mark`],
  ['?', t`Question mark`],
  ['#', t`Hash`],
  ['%', t`Percent`],
  ['^', t`Caret`],
  ['@', t`At sign`],
  [';', t`Semicolon`],
  ['(', t`Open parenthesis`],
  [')', t`Close parenthesis`],
  ['[', t`Open bracket`],
  [']', t`Close bracket`],
  ['{', t`Open brace`],
  ['}', t`Close brace`],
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
      label={t`Terminal keys`}
      flexDirection="column"
      items="stretch"
      p="$1"
      bg="$background"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <KeyRow label={t`Control keys`}>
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
        label={t`Symbols`}
        before={
          <>
            {onCopy ? (
              <KeyButton label={t`Copy`} icon={Copy} grows={false} onPress={onCopy} />
            ) : null}
            {onPaste ? (
              <KeyButton label={t`Paste`} icon={ClipboardPaste} grows={false} onPress={onPaste} />
            ) : null}
          </>
        }
        after={
          onHideKeyboard ? (
            <KeyButton
              label={t`Hide keyboard`}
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
