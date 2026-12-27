'use dom';

import '@xterm/xterm/css/xterm.css';

import { focusRing, motion, scale, thumbWidth } from '@tsynapse/ui/plain';
import { useDOMImperativeHandle } from 'expo/dom';
import { useEffect, useEffectEvent, useRef } from 'react';

import { createEmulator } from './emulator';
import { measureWithElements } from './measure-with-elements';
import type { EmulatorCommand, EmulatorHandle, EmulatorViewProps } from './emulator-types';

const { space } = scale;
const around = [space['1.5'], space[1], space[1], space[2]].map((side) => `${side}px`).join(' ');
const scrollbarLikeOthers = `
  .tsyn-terminal .xterm-scrollable-element > .scrollbar.vertical > .slider {
    left: ${space[1]}px !important;
    width: ${thumbWidth}px !important;
    border-radius: ${thumbWidth / 2}px;
  }
  .tsyn-terminal .xterm-scrollable-element > .visible { transition-duration: ${motion.standard}ms; }
  .tsyn-terminal .xterm-scrollable-element > .invisible.fade { transition-duration: ${motion.relaxed}ms; }
  @media (prefers-reduced-motion: reduce) {
    .tsyn-terminal .xterm-scrollable-element > .scrollbar.scrollbar { transition: none; }
  }
`;

export default function EmulatorView({ ref, settings, fillsWindow, ...events }: EmulatorViewProps) {
  const host = useRef<HTMLDivElement>(null);
  const emulator = useRef<ReturnType<typeof createEmulator>>(null);
  const onReady = useEffectEvent(events.onReady);
  const onResize = useEffectEvent(events.onResize);
  const onInput = useEffectEvent(events.onInput);
  const onBinary = useEffectEvent(events.onBinary);
  const onWritten = useEffectEvent(events.onWritten);
  const onSelection = useEffectEvent(events.onSelection);
  const onCopy = useEffectEvent(events.onCopy);
  const onPaste = useEffectEvent(events.onPaste);
  const onPicture = useEffectEvent(events.onPicture);
  const onUnreadable = useEffectEvent(events.onUnreadable);
  const onLink = useEffectEvent(events.onLink);
  const onTitle = useEffectEvent(events.onTitle);
  const onLeave = useEffectEvent(events.onLeave);
  const create = useEffectEvent((element: HTMLElement) => {
    if (fillsWindow) measureWithElements();
    return createEmulator(element, settings, {
      onReady,
      onResize,
      onInput,
      onBinary,
      onWritten,
      onSelection,
      onCopy,
      onPaste,
      onPicture,
      onUnreadable,
      onLink,
      onTitle,
      onLeave,
    });
  });

  useDOMImperativeHandle<EmulatorHandle>(
    ref ?? null,
    () => ({ run: (command) => emulator.current?.run(command as EmulatorCommand) }),
    [],
  );

  useEffect(() => {
    if (!host.current) return undefined;
    const created = create(host.current);
    emulator.current = created;
    return () => {
      emulator.current = null;
      created.dispose();
    };
  }, []);

  useEffect(() => emulator.current?.apply(settings), [settings]);

  const { theme, focusColor, touch } = settings;
  return (
    <div
      className="tsyn-terminal"
      style={{
        position: fillsWindow ? 'fixed' : 'absolute',
        inset: 0,
        overflow: 'hidden',
        background: theme.background,
      }}
    >
      <style>
        {`
          .tsyn-terminal .xterm { touch-action: none; -webkit-touch-callout: none; }
          .tsyn-terminal .xterm-viewport { background-color: transparent; }
          ${touch ? '' : `.tsyn-terminal:focus-within { box-shadow: inset 0 0 0 ${focusRing.outlineWidth}px ${focusColor}; }`}
          ${touch ? '' : scrollbarLikeOthers}
        `}
      </style>
      <div ref={host} style={{ position: 'absolute', inset: around }} />
    </div>
  );
}
