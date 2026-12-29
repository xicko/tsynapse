'use dom';

import { focusRing } from '@tsynapse/ui/plain';
import { useDOMImperativeHandle } from 'expo/dom';
import { useEffect, useEffectEvent, useRef } from 'react';

import { isPlayerCommand, type PlayerHandle, type PlayerViewProps } from './player-types';
import { createStage } from './stage';

export default function PlayerView({ ref, settings, fillsWindow, ...events }: PlayerViewProps) {
  const host = useRef<HTMLDivElement>(null);
  const frame = useRef<HTMLDivElement>(null);
  const stage = useRef<ReturnType<typeof createStage>>(null);
  const onReady = useEffectEvent(events.onReady);
  const onShown = useEffectEvent(events.onShown);
  const onFresh = useEffectEvent(events.onFresh);
  const onSlow = useEffectEvent(events.onSlow);
  const onUnable = useEffectEvent(events.onUnable);
  const onFit = useEffectEvent(events.onFit);
  const onMessage = useEffectEvent(events.onMessage);
  const create = useEffectEvent((around: HTMLElement, element: HTMLElement) =>
    createStage(around, element, settings, {
      onReady,
      onShown,
      onFresh,
      onSlow,
      onUnable,
      onFit,
      onMessage,
    }),
  );

  useDOMImperativeHandle<PlayerHandle>(
    ref ?? null,
    () => ({
      run: (command: unknown) => {
        if (isPlayerCommand(command)) stage.current?.run(command);
      },
    }),
    [],
  );

  useEffect(() => {
    if (!host.current || !frame.current) return undefined;
    const created = create(host.current, frame.current);
    stage.current = created;
    onReady();
    return () => {
      stage.current = null;
      created.dispose();
    };
  }, []);

  return (
    <div
      ref={host}
      className="tsyn-screen"
      style={{
        position: fillsWindow ? 'fixed' : 'absolute',
        inset: 0,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        overflow: 'hidden',
      }}
    >
      <style>
        {`
          .tsyn-screen-frame { touch-action: none; user-select: none; -webkit-user-select: none; -webkit-touch-callout: none; }
          ${settings.touch ? '' : `.tsyn-screen-frame:focus-within { box-shadow: 0 0 0 ${focusRing.outlineWidth}px ${settings.focusColor}; }`}
          @media (prefers-reduced-motion: reduce) { .tsyn-screen-frame > * { transition: none !important; } }
        `}
      </style>
      <div
        ref={frame}
        className="tsyn-screen-frame"
        style={{
          position: 'relative',
          flexShrink: 0,
          borderRadius: settings.corner,
          overflow: 'hidden',
          cursor: 'default',
        }}
      />
    </div>
  );
}
