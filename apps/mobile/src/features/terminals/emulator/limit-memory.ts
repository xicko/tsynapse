import type { Terminal } from '@xterm/xterm';

const cellsBetweenClears = 100_000;
const mostLinks = 10_000;
const longestLink = 2048;
const linkCode = 8;

type Cache = { readonly clear: () => void };

type Internals = {
  readonly _themeService: {
    readonly colors: { readonly contrastCache: Cache; readonly halfContrastCache: Cache };
  };
  readonly _renderService: {
    readonly _renderer: { readonly value: { readonly _widthCache: Cache } };
  };
  readonly _oscLinkService: { readonly _dataByLinkId: ReadonlyMap<number, unknown> };
};

const internalsOf = (terminal: Terminal) => Reflect.get(terminal, '_core') as Internals;

export function clearCaches(terminal: Terminal) {
  const { _renderService: rendering, _themeService: theme } = internalsOf(terminal);
  theme.colors.contrastCache.clear();
  theme.colors.halfContrastCache.clear();
  rendering._renderer.value._widthCache.clear();
}

export function linkCount(terminal: Terminal): number {
  return internalsOf(terminal)._oscLinkService._dataByLinkId.size;
}

export function limitMemory(terminal: Terminal) {
  let drawn = 0;
  terminal.onRender(({ start, end }) => {
    drawn += (end - start + 1) * terminal.cols;
    if (drawn < cellsBetweenClears) return;
    drawn = 0;
    clearCaches(terminal);
  });
  terminal.parser.registerOscHandler(linkCode, (data) => {
    const target = data.slice(data.indexOf(';') + 1);
    return target.length > longestLink || (target !== '' && linkCount(terminal) >= mostLinks);
  });
}
