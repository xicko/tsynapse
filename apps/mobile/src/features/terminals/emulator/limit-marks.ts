import { Unicode11Addon } from '@xterm/addon-unicode11';
import type { IUnicodeVersionProvider, Terminal } from '@xterm/xterm';

const version = '11, few marks';
const mostMarks = 8;
const joinBit = 1;
const widthShift = 1;
const widthMask = 3;
const countShift = 3;

interface UnicodeAddon {
  activate(terminal: { readonly unicode: Pick<Terminal['unicode'], 'register'> }): void;
}

function unicode11(): IUnicodeVersionProvider | undefined {
  const addon: UnicodeAddon = new Unicode11Addon();
  let provider: IUnicodeVersionProvider | undefined;
  const register = (registered: IUnicodeVersionProvider) => void (provider = registered);
  addon.activate({ unicode: { register } });
  return provider;
}

const widthOf = (properties: number) => (properties >> widthShift) & widthMask;

export function limitMarks(terminal: Terminal) {
  const known = unicode11();
  if (!known) return;
  const wcwidth = (codepoint: number) => known.wcwidth(codepoint);
  terminal.unicode.register({
    version,
    wcwidth,
    charProperties: (codepoint, preceding) => {
      const width = wcwidth(codepoint);
      const widthBefore = widthOf(preceding);
      if (width > 0 || widthBefore === 0) return width << widthShift;
      const count = (preceding >> countShift) + 1;
      if (count > mostMarks) return 1 << widthShift;
      return (count << countShift) | (widthBefore << widthShift) | joinBit;
    },
  });
  terminal.unicode.activeVersion = version;
}
