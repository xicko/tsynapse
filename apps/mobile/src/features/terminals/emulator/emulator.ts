import { codeFont } from '@tsynapse/ui/plain';
import { FitAddon } from '@xterm/addon-fit';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { Terminal } from '@xterm/xterm';

import { decodeBase64 } from '../connection/bytes';

import type { EmulatorCommand, EmulatorEvents, EmulatorSettings } from './emulator-types';
import { mayRun } from './inserted-text';
import { keySequence } from './key-sequence';
import { limitMarks } from './limit-marks';
import { limitMemory } from './limit-memory';
import { linkTarget } from './link-target';
import { createOutputWriter } from './output-writer';
import { takePasted } from './pasted';
import { keepSelection } from './selection';
import { attachSoftKeyboard } from './soft-keyboard';
import { attachTouch } from './touch';

const scrollback = 5000;
const readableContrast = 4.5;
const settleDelay = 60;
const titleDelay = 300;
const scrollbarWidth = 10;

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
    fontFamily: codeFont,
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
  let pressed = false;
  let ready = false;
  let selected = false;
  let isFitting = false;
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
    isFitting = true;
    keepSelection(terminal, () => fitter.fit());
    isFitting = false;
    noteSelection();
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

  function noteSelection() {
    if (isFitting || selected === terminal.hasSelection()) return;
    selected = terminal.hasSelection();
    events.onSelection(selected);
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
    takePasted(event.clipboardData, {
      onText: events.onPaste,
      onPicture: events.onPicture,
      onUnreadable: events.onUnreadable,
    });
  }

  function onInsert(event: InputEvent) {
    if (!event.cancelable || !mayRun(event.data ?? '')) return;
    event.preventDefault();
    event.stopPropagation();
    events.onPaste(event.data ?? '');
  }

  terminal.loadAddon(fitter);
  limitMarks(terminal);
  terminal.loadAddon(new WebLinksAddon(onLink));
  terminal.attachCustomKeyEventHandler(onShortcut);
  terminal.onBinary(events.onBinary);
  terminal.onKey(() => (pressed = true));
  terminal.onData((text) => {
    const isOldAnswer = source === 'keys' && !pressed && writer.readsOldOutput();
    pressed = false;
    if (!isOldAnswer) events.onInput(text, source !== 'exact');
  });
  terminal.onSelectionChange(noteSelection);
  terminal.onTitleChange((next) => {
    title = next;
    titling ??= setTimeout(() => {
      titling = undefined;
      events.onTitle(title);
    }, titleDelay);
  });

  terminal.open(host);
  limitMemory(terminal);
  const capturing = { capture: true, signal: listening.signal };
  host.addEventListener('paste', onPaste, capturing);
  host.addEventListener('beforeinput', onInsert, capturing);
  const field = settings.touch ? attachSoftKeyboard(terminal, type) : terminal.textarea;
  field?.setAttribute('aria-label', settings.label);
  const detachTouch = attachTouch(host, terminal, noteSelection);
  const resizing = new ResizeObserver(fitSoon);
  resizing.observe(host);
  fit();

  function run(command: EmulatorCommand) {
    switch (command.do) {
      case 'begin': {
        writer.begin(command.stream, command.replay);
        return;
      }
      case 'write': {
        writer.write(command.stream, decodeBase64(command.base64));
        return;
      }
      case 'press': {
        const isApplication = terminal.modes.applicationCursorKeysMode;
        const sequence = keySequence(command.key, command.modifiers, isApplication);
        as('exact', () => terminal.input(sequence));
        return;
      }
      case 'insert': {
        as('exact', () => terminal.input(command.text));
        return;
      }
      case 'paste': {
        as('exact', () => terminal.paste(command.text));
        return;
      }
      case 'copy': {
        copySelection();
        terminal.clearSelection();
        return;
      }
      case 'focus': {
        terminal.focus();
        return;
      }
      case 'blur': {
        terminal.blur();
        return;
      }
    }
  }

  return {
    run,
    apply: (next) => {
      const wanted = JSON.stringify(next);
      if (wanted === applied) return;
      applied = wanted;
      terminal.options = appearanceOf(next);
      field?.setAttribute('aria-label', next.label);
      fitSoon();
    },
    dispose: () => {
      clearTimeout(settling);
      clearTimeout(titling);
      listening.abort();
      detachTouch();
      resizing.disconnect();
      terminal.dispose();
    },
  };
}
