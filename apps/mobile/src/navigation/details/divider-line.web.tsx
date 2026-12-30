import { t } from '@lingui/core/macro';
import { Minus, Plus, RotateCcw } from '@tamagui/lucide-icons';
import { menuTrigger, scale } from '@tsynapse/ui';
import { useEffect, useEffectEvent, useRef } from 'react';
import { View, type TamaguiElement } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import type { DividerLineProps } from './divider-line';

const step = 24;
const stepOfMenu = 96;

const upright = {
  t: 0,
  b: 0,
  l: 0,
  borderLeftWidth: '$line.strong',
  cursor: 'col-resize',
} as const;
const level = {
  l: 0,
  r: 0,
  t: 0,
  borderTopWidth: '$line.strong',
  cursor: 'row-resize',
} as const;

const gripLength = scale.space[8];
const gripWidth = scale.space[1];
const besideTheLine = -(gripWidth + scale.line.strong) / 2;

function Grip({ isUpright }: { readonly isUpright: boolean }) {
  return (
    <View
      aria-hidden
      position="absolute"
      pointerEvents="none"
      rounded="$round"
      bg="$borderStrong"
      {...(isUpright
        ? { t: '50%', l: besideTheLine, mt: -gripLength / 2, width: gripWidth, height: gripLength }
        : {
            l: '50%',
            t: besideTheLine,
            ml: -gripLength / 2,
            height: gripWidth,
            width: gripLength,
          })}
    />
  );
}

const isPlain = ({ altKey, ctrlKey, metaKey }: KeyboardEvent) => !altKey && !ctrlKey && !metaKey;

export function DividerLine({
  label,
  orientation,
  value,
  least,
  most,
  towardsEnd = 1,
  grip = pageEdge,
  onMove,
  onDone,
  onReset,
}: DividerLineProps) {
  const ref = useRef<TamaguiElement>(null);
  const isUpright = orientation === 'vertical';
  const valueNow = useEffectEvent(() => value);
  const put = (wanted: number) => {
    const next = Math.min(most, Math.max(least, Math.round(wanted)));
    onMove(next);
    return next;
  };
  const move = useEffectEvent(put);
  const done = useEffectEvent((last: number) => onDone(last));
  const reset = useEffectEvent(() => onReset());

  useEffect(() => {
    const divider = ref.current;
    if (!(divider instanceof HTMLElement)) return undefined;
    let grabbed: { readonly at: number; readonly value: number } | undefined;
    let last = 0;
    const placeOf = ({ clientX, clientY }: PointerEvent) => (isUpright ? clientX : clientY);
    const grab = (event: PointerEvent) => {
      if (event.button !== 0) return;
      last = valueNow();
      grabbed = { at: placeOf(event), value: last };
      divider.setPointerCapture(event.pointerId);
    };
    const drag = (event: PointerEvent) => {
      if (grabbed) last = move(grabbed.value + towardsEnd * (placeOf(event) - grabbed.at));
    };
    const letGo = () => {
      if (grabbed) done(last);
      grabbed = undefined;
    };
    const press = (event: KeyboardEvent) => {
      const wanted = {
        [isUpright ? 'ArrowLeft' : 'ArrowUp']: valueNow() - towardsEnd * step,
        [isUpright ? 'ArrowRight' : 'ArrowDown']: valueNow() + towardsEnd * step,
        Home: 0,
        End: Infinity,
      }[event.key];
      if (wanted === undefined || !isPlain(event)) return;
      event.preventDefault();
      done(move(wanted));
    };
    const putBack = () => reset();
    const keepFocus = (event: MouseEvent) => event.preventDefault();
    const stop = new AbortController();
    const { signal } = stop;
    divider.addEventListener('mousedown', keepFocus, { signal });
    divider.addEventListener('pointerdown', grab, { signal });
    divider.addEventListener('pointermove', drag, { signal });
    divider.addEventListener('pointerup', letGo, { signal });
    divider.addEventListener('pointercancel', letGo, { signal });
    divider.addEventListener('keydown', press, { signal });
    divider.addEventListener('dblclick', putBack, { signal });
    return () => stop.abort();
  }, [isUpright, towardsEnd]);

  const sizes = [
    { name: 'bigger', label: t`Bigger`, icon: Plus, run: () => onDone(put(value + stepOfMenu)) },
    { name: 'smaller', label: t`Smaller`, icon: Minus, run: () => onDone(put(value - stepOfMenu)) },
    { name: 'normal', label: t`Normal size`, icon: RotateCcw, run: onReset },
  ];

  return (
    <View z="$lifted">
      <View
        {...menuTrigger(label, sizes)}
        ref={ref}
        role="separator"
        aria-label={label}
        aria-orientation={orientation}
        aria-valuemin={Math.round(least)}
        aria-valuemax={Math.round(most)}
        aria-valuenow={Math.round(value)}
        tabIndex={0}
        position="absolute"
        {...(isUpright ? { ...upright, width: grip } : { ...level, height: grip })}
        select="none"
        touchAction="none"
        borderColor="transparent"
        outlineWidth={0}
        hoverStyle={{ borderColor: '$accentBorder' }}
        pressStyle={{ borderColor: '$accentText' }}
        focusVisibleStyle={{ borderColor: '$accentText' }}
      >
        <Grip isUpright={isUpright} />
      </View>
    </View>
  );
}
