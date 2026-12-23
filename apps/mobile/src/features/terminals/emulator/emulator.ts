import { FitAddon } from '@xterm/addon-fit';
import { Unicode11Addon } from '@xterm/addon-unicode11';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { Terminal } from '@xterm/xterm';

import { fromBase64 } from '../connection/bytes';

import type { EmulatorCommand, EmulatorEvents, EmulatorSettings } from './emulator-types';
import { keySequence } from './key-sequence';
import { linkTarget } from './link-target';
import { createOutputWriter } from './output-writer';
import { attachSoftKeyboard } from './soft-keyboard';
import { attachTouch } from './touch';

const scrollback = 5000;
const readableContrast = 4.5;
const settleDelay = 60;
const titleDelay = 300;
const scrollbarWidth = 10;
const fontFamily = 'ui-monospace, Menlo, "Cascadia Mono", Consolas, "DejaVu Sans Mono", monospace';

type Emulator = {
  readonly run: (command: EmulatorCommand) => void;
  readonly apply: (settings: EmulatorSettings) => void;
  readonly dispose: () => void;
};

function appearanceOf({ theme, fontSize, screenReader }: EmulatorSettings) {
  return { theme, fontSize, screenReaderMode: screenReader };
}

export function createEmulator(
  host: HTMLElement,
  settings: EmulatorSettings,
  events: EmulatorEvents,
): Emulator {
  function onLink(_: MouseEvent, text: string) {
    const target = linkTarget(text);
    if (target !== undefined) events.onLink(target);
  }

  const terminal = new Terminal({
    ...appearanceOf(settings),
    allowProposedApi: true,
    fontFamily,
    scrollback,
    minimumContrastRatio: readableContrast,
    overviewRuler: { width: scrollbarWidth },
    linkHandler: { activate: onLink },
    logLevel: 'off',
  });
  const fitter = new FitAddon();
  const writer = createOutputWriter(terminal, events.onWritten);
  const listening = new AbortController();
  let source: 'keys' | 'typed' | 'exact' = 'keys';
  let ready = false;
  let selected = false;
  let settling: ReturnType<typeof setTimeout> | undefined;
  let titling: ReturnType<typeof setTimeout> | undefined;
  let title = '';
  let applied = JSON.stringify(settings);

  function as(origin: typeof source, work: () => void) {
    source = origin;
    try {
      work();
    } finally {
      source = 'keys';
    }
  }

  const type = (text: string) => as('typed', () => terminal.input(text));

  function fit() {
    if (host.clientWidth === 0 || host.clientHeight === 0) return;
    const { cols, rows } = terminal;
    fitter.fit();
    const size = { columns: terminal.cols, rows: terminal.rows };
    if (!ready) {
      ready = true;
      events.onReady(size);
    } else if (size.columns !== cols || size.rows !== rows) {
      events.onResize(size);
    }
  }

  function fitSoon() {
    clearTimeout(settling);
    settling = setTimeout(fit, settleDelay);
  }

  function copySelection() {
    if (terminal.hasSelection()) events.onCopy(terminal.getSelection());
  }

  function onShortcut(event: KeyboardEvent): boolean {
    if (!event.ctrlKey || !event.shiftKey || event.altKey || event.metaKey) return true;
    const isCopy = event.code === 'KeyC';
    const isLeave = event.code === 'KeyL';
    if (!isCopy && !isLeave) return true;
    event.preventDefault();
    if (event.type === 'keydown' && isCopy) copySelection();
    if (event.type === 'keydown' && isLeave) events.onLeave();
    return false;
  }

  function onPaste(event: ClipboardEvent) {
    event.preventDefault();
    event.stopPropagation();
    const text = event.clipboardData?.getData('text/plain') ?? '';
    if (text !== '') events.onPaste(text);
  }

  terminal.loadAddon(fitter);
  terminal.loadAddon(new Unicode11Addon());
  terminal.unicode.activeVersion = '11';
  terminal.loadAddon(new WebLinksAddon(onLink));
  terminal.attachCustomKeyEventHandler(onShortcut);
  terminal.onBinary(events.onBinary);
  terminal.onData((text) => {
    if (source === 'keys' && writer.isReplaying()) return;
    events.onInput(text, source !== 'exact');
  });
  terminal.onSelectionChange(() => {
    if (selected === terminal.hasSelection()) return;
    selected = terminal.hasSelection();
    events.onSelection(selected);
  });
  terminal.onTitleChange((next) => {
    title = next;
    titling ??= setTimeout(() => {
      titling = undefined;
      events.onTitle(title);
    }, titleDelay);
  });

  terminal.open(host);
  host.addEventListener('paste', onPaste, { capture: true, signal: listening.signal });
  const field = terminal.textarea;
  field?.setAttribute('aria-label', settings.label);
  const detachKeyboard =
    settings.touch && field
      ? attachSoftKeyboard(host, field, { onType: type, onInsert: events.onPaste })
      : undefined;
  const detachTouch = attachTouch(host, terminal);
  const resizing = new ResizeObserver(fitSoon);
  resizing.observe(host);
  fit();

  function run(command: EmulatorCommand) {
    switch (command.do) {
      case 'begin':
        return writer.begin(command.stream, command.replay);
      case 'write':
        return writer.write(command.stream, fromBase64(command.base64));
      case 'press': {
        const isApplication = terminal.modes.applicationCursorKeysMode;
        const sequence = keySequence(command.key, command.modifiers, isApplication);
        return as('exact', () => terminal.input(sequence));
      }
      case 'insert':
        return as('exact', () => terminal.input(command.text));
      case 'paste':
        return as('exact', () => terminal.paste(command.text));
      case 'copy':
        copySelection();
        return terminal.clearSelection();
      case 'focus':
        return terminal.focus();
      case 'blur':
        return terminal.blur();
    }
  }

  return {
    run,
    apply: (next) => {
      const wanted = JSON.stringify(next);
      if (wanted === applied) return;
      applied = wanted;
      terminal.options = appearanceOf(next);
      terminal.textarea?.setAttribute('aria-label', next.label);
      fitSoon();
    },
    dispose: () => {
      clearTimeout(settling);
      clearTimeout(titling);
      listening.abort();
      detachKeyboard?.();
      detachTouch();
      resizing.disconnect();
      terminal.dispose();
    },
  };
}
