'use dom';

import 'maplibre-gl/dist/maplibre-gl.css';

import { focusRing, motion, scale } from '@tsynapse/ui/plain';
import { useEffect, useEffectEvent, useRef } from 'react';

import { createMap, type DrawnMap } from './create-map';
import type { MapColors, MapViewProps } from './map-types';

const { size, fontSize, line } = scale;

const looks = `
  .tsyn-map { position: absolute; inset: 0; background: var(--ground); }
  .tsyn-map .maplibregl-canvas:focus-visible { outline: ${focusRing.outlineWidth}px solid var(--route); outline-offset: ${focusRing.outlineOffset}px; }
  .tsyn-point {
    display: grid; place-items: center; width: ${size[8]}px; height: ${size[8]}px;
    padding: 0; border: 0; background: none; cursor: grab; touch-action: none; outline: none;
    -webkit-tap-highlight-color: transparent;
  }
  .tsyn-point:active { cursor: grabbing; }
  .tsyn-point span {
    display: grid; place-items: center; box-sizing: border-box;
    width: ${size[5]}px; height: ${size[5]}px; border-radius: 50%;
    border: ${line.strong}px solid var(--edge); background: var(--route); color: var(--on-route);
    font: 600 ${fontSize[1]}px/1 system-ui, sans-serif;
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.3);
    transition: transform ${motion.standard}ms cubic-bezier(0.23, 1, 0.32, 1), box-shadow ${motion.standard}ms;
  }
  .tsyn-point span:empty::after {
    content: ''; width: ${size[2]}px; height: ${size[2]}px; border-radius: 50%; background: var(--on-route);
  }
  .tsyn-point[data-chosen='true'] span { transform: scale(1.35); }
  .tsyn-point:focus-visible span { box-shadow: 0 0 0 ${focusRing.outlineWidth}px var(--ground), 0 0 0 ${focusRing.outlineWidth * 2}px var(--route); }
  .tsyn-phone { position: relative; width: ${size[7]}px; height: ${size[7]}px; pointer-events: none; }
  .tsyn-phone::before {
    content: ''; position: absolute; inset: 0; border-radius: 50%; background: var(--route); opacity: 0.18;
  }
  .tsyn-phone b {
    position: absolute; inset: ${size[2.5]}px; border-radius: 50%; background: var(--route);
    border: ${size['0.5'] + 1}px solid var(--edge); box-sizing: border-box; box-shadow: 0 1px 4px rgba(0, 0, 0, 0.3);
  }
  .tsyn-phone i { position: absolute; inset: 0; opacity: 0; transition: opacity ${motion.standard}ms; }
  .tsyn-phone[data-goes='true'] i { opacity: 1; }
  .tsyn-phone i::before {
    content: ''; position: absolute; left: 50%; top: 1px; margin-left: -${size['1.5']}px;
    border: ${size['1.5']}px solid transparent; border-top: 0; border-bottom: ${size[2]}px solid var(--route);
  }
  @media (prefers-reduced-motion: reduce) { .tsyn-map * { transition: none !important; } }
`;

const names = {
  '--ground': 'ground',
  '--route': 'route',
  '--on-route': 'onRoute',
  '--edge': 'edge',
} as const satisfies Record<string, keyof MapColors>;

export default function MapView({ dom: _, ...props }: MapViewProps) {
  const host = useRef<HTMLDivElement>(null);
  const map = useRef<DrawnMap>(null);
  const { colors } = props;
  const readPiece = useEffectEvent(props.readPiece);
  const onReady = useEffectEvent(props.onReady);
  const onProblem = useEffectEvent(props.onProblem);
  const onPress = useEffectEvent(props.onPress);
  const onChoose = useEffectEvent(props.onChoose);
  const onMove = useEffectEvent(props.onMove);
  const onSight = useEffectEvent(props.onSight);
  const draw = useEffectEvent((element: HTMLElement) =>
    createMap(element, props, {
      readPiece,
      onReady,
      onProblem,
      onPress,
      onChoose,
      onMove,
      onSight,
    }),
  );

  useEffect(() => {
    if (!host.current) return undefined;
    try {
      map.current = draw(host.current);
    } catch {
      onProblem('no-graphics');
    }
    return () => {
      map.current?.dispose();
      map.current = null;
    };
  }, []);

  useEffect(() => map.current?.show(props));

  const variables = Object.fromEntries(
    Object.entries(names).map(([name, color]) => [name, colors[color]]),
  );
  return (
    <div className="tsyn-map" style={variables}>
      <style>{looks}</style>
      <div ref={host} style={{ position: 'absolute', inset: 0 }} />
    </div>
  );
}
