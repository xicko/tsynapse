import { useEffect, useRef } from 'react';
import { View, type TamaguiElement } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import { useLayoutStore } from '../layout-store';
import type { ListWidth } from './use-list-width';

const step = 24;

export function PaneDivider({ width, least, most }: ListWidth) {
  const ref = useRef<TamaguiElement>(null);
  const setListWidth = useLayoutStore((state) => state.setListWidth);
  const keepListWidth = useLayoutStore((state) => state.keepListWidth);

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
      if (grabbed) setListWidth(limit(grabbed.width + clientX - grabbed.at));
    };
    const letGo = () => {
      if (grabbed) keepListWidth();
      grabbed = undefined;
    };
    const press = (event: KeyboardEvent) => {
      const wanted = {
        ArrowLeft: widthNow() - step,
        ArrowRight: widthNow() + step,
        Home: 0,
        End: Infinity,
      }[event.key];
      if (wanted === undefined || event.altKey || event.ctrlKey || event.metaKey) return;
      event.preventDefault();
      setListWidth(limit(wanted));
      keepListWidth();
    };
    const reset = () => {
      setListWidth(undefined);
      keepListWidth();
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
  }, [setListWidth, keepListWidth]);

  return (
    <View z={1}>
      <View
        ref={ref}
        role="separator"
        aria-label="Width of the list"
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
