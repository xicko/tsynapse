'use dom';

import { motion } from '@tsynapse/ui/plain';
import { useDOMImperativeHandle } from 'expo/dom';
import { useEffect, useEffectEvent, useRef } from 'react';

import { createPainter } from './painter';
import { isPictureCommand, type PictureHandle, type PictureViewProps } from './picture-types';

const whole = { position: 'absolute', inset: 0, width: '100%', height: '100%' } as const;
const middle = {
  position: 'absolute',
  inset: 0,
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
} as const;
const glowing = {
  ...whole,
  transform: 'scale(1.3)',
  filter: 'blur(32px) brightness(0.45) saturate(1.2)',
} as const;
const size = `${motion.standard}ms cubic-bezier(0.23, 1, 0.32, 1)`;

export default function PictureView({ ref, ...props }: PictureViewProps) {
  const { label, ground, corner, left, fillsWindow } = props;
  const room = useRef<HTMLDivElement>(null);
  const glow = useRef<HTMLCanvasElement>(null);
  const frame = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const painter = useRef<ReturnType<typeof createPainter>>(null);
  const onFit = useEffectEvent(props.onFit);

  useDOMImperativeHandle<PictureHandle>(
    ref ?? null,
    () => ({
      run: (command: unknown) => {
        if (isPictureCommand(command)) painter.current?.run(command);
      },
    }),
    [],
  );

  useEffect(() => {
    if (!room.current || !frame.current || !canvas.current || !glow.current) return undefined;
    const stage = {
      room: room.current,
      frame: frame.current,
      canvas: canvas.current,
      glow: glow.current,
    };
    const created = createPainter(stage, onFit);
    painter.current = created;
    return () => {
      painter.current = null;
      created.dispose();
    };
  }, []);

  return (
    <div
      style={{
        ...whole,
        position: fillsWindow ? 'fixed' : 'absolute',
        overflow: 'hidden',
        background: ground,
      }}
    >
      <canvas ref={glow} aria-hidden style={glowing} />
      <div ref={room} style={{ ...middle, left, margin: corner }}>
        <div
          ref={frame}
          style={{
            position: 'relative',
            flexShrink: 0,
            borderRadius: corner,
            overflow: 'hidden',
            transition: `width ${size}, height ${size}`,
          }}
        >
          <canvas ref={canvas} role="img" aria-label={label} style={whole} />
        </div>
      </div>
    </div>
  );
}
