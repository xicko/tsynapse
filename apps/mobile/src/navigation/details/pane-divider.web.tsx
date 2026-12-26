import { useEffect, useRef } from 'react';
import { View, type TamaguiElement } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import { useLayoutStore } from '../layout-store';
import type { DividedWidth } from './divided-width';

const step = 24;
const looks = {
  listWidth: { label: 'Width of the list', towardsEnd: 1 },
  panelWidth: { label: 'Width of the panel', towardsEnd: -1 },
} as const;

export function PaneDivider({ of, width, least, most }: DividedWidth) {
  const ref = useRef<TamaguiElement>(null);
  const setWidth = useLayoutStore((state) => state.setWidth);
  const keepWidth = useLayoutStore((state) => state.keepWidth);
  const { label, towardsEnd } = looks[of];

  useEffect(() => {
    const divider = ref.current;
    if (!(divider instanceof HTMLElement)) return undefined;
    let grabbed: { readonly at: number; readonly width: number } | undefined;
    const widthNow = () => Number(divider.getAttribute('aria-valuenow'));
    const limit = (wanted: number) =>
      Math.min(
        Number(divider.getAttribute('aria-valuemax')),
        Math.max(Number(divider.getAttribute('aria-valuemin')), Math.round(wanted)),
      );
    const grab = (event: PointerEvent) => {
      if (event.button !== 0) return;
      grabbed = { at: event.clientX, width: widthNow() };
      divider.setPointerCapture(event.pointerId);
    };
    const drag = ({ clientX }: PointerEvent) => {
      if (grabbed) setWidth(of, limit(grabbed.width + towardsEnd * (clientX - grabbed.at)));
    };
    const letGo = () => {
      if (grabbed) keepWidth(of);
      grabbed = undefined;
    };
    const press = (event: KeyboardEvent) => {
      const wanted = {
        ArrowLeft: widthNow() - towardsEnd * step,
        ArrowRight: widthNow() + towardsEnd * step,
        Home: 0,
        End: Infinity,
      }[event.key];
      if (wanted === undefined || event.altKey || event.ctrlKey || event.metaKey) return;
      event.preventDefault();
      setWidth(of, limit(wanted));
      keepWidth(of);
    };
    const reset = () => {
      setWidth(of, undefined);
      keepWidth(of);
    };
    const stop = new AbortController();
    const { signal } = stop;
    divider.addEventListener('pointerdown', grab, { signal });
    divider.addEventListener('pointermove', drag, { signal });
    divider.addEventListener('pointerup', letGo, { signal });
    divider.addEventListener('pointercancel', letGo, { signal });
    divider.addEventListener('keydown', press, { signal });
    divider.addEventListener('dblclick', reset, { signal });
    return () => stop.abort();
  }, [of, towardsEnd, setWidth, keepWidth]);

  return (
    <View z={1}>
      <View
        ref={ref}
        role="separator"
        aria-label={label}
        aria-orientation="vertical"
        aria-valuemin={least}
        aria-valuemax={most}
        aria-valuenow={width}
        tabIndex={0}
        position="absolute"
        t={0}
        b={0}
        l={0}
        width={pageEdge}
        cursor="col-resize"
        select="none"
        touchAction="none"
        borderLeftWidth={2}
        borderColor="transparent"
        outlineWidth={0}
        hoverStyle={{ borderColor: '$accentBorder' }}
        pressStyle={{ borderColor: '$accentText' }}
        focusVisibleStyle={{ borderColor: '$accentText' }}
      />
    </View>
  );
}
