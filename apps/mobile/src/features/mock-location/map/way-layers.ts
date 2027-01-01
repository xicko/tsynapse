import type { GeoJSONSource, Map } from 'maplibre-gl';

import type { GeoPoint } from '@tsynapse/api';
import type { MapColors } from './map-types';

export const routeSource = 'way';
const ends = 'ends';
const widths = { edge: 9, line: 5, dot: 5, ring: 3 } as const;
const wholeTurn = 360;

function steady(way: readonly GeoPoint[]): [number, number][] {
  let before = way[0]?.longitude ?? 0;
  return way.map(({ latitude, longitude }) => {
    const turns = Math.round((before - longitude) / wholeTurn);
    before = longitude + turns * wholeTurn;
    return [before, latitude];
  });
}

const lineOf = (way: readonly GeoPoint[]) => ({
  type: 'Feature' as const,
  properties: {},
  geometry: { type: 'LineString' as const, coordinates: steady(way) },
});

const dotsOf = (points: readonly GeoPoint[]) => ({
  type: 'Feature' as const,
  properties: {},
  geometry: { type: 'MultiPoint' as const, coordinates: steady(points) },
});

export function addWay(map: Map, { route, onRoute, edge }: MapColors): void {
  const labels = map.getStyle().layers.find(({ type }) => type === 'symbol')?.id;
  const round = { 'line-cap': 'round', 'line-join': 'round' } as const;
  map.addSource(routeSource, { type: 'geojson', data: lineOf([]) });
  map.addSource(ends, { type: 'geojson', data: dotsOf([]) });
  map.addLayer(
    {
      id: 'way-edge',
      type: 'line',
      source: routeSource,
      layout: round,
      paint: { 'line-color': edge, 'line-width': widths.edge },
    },
    labels,
  );
  map.addLayer(
    {
      id: 'way-line',
      type: 'line',
      source: routeSource,
      layout: round,
      paint: { 'line-color': route, 'line-width': widths.line },
    },
    labels,
  );
  map.addLayer({
    id: 'way-ends',
    type: 'circle',
    source: ends,
    paint: {
      'circle-radius': widths.dot,
      'circle-color': onRoute,
      'circle-stroke-color': route,
      'circle-stroke-width': widths.ring,
    },
  });
}

export function paintWay(map: Map, { route, onRoute, edge }: MapColors): void {
  map.setPaintProperty('way-edge', 'line-color', edge);
  map.setPaintProperty('way-line', 'line-color', route);
  map.setPaintProperty('way-ends', 'circle-color', onRoute);
  map.setPaintProperty('way-ends', 'circle-stroke-color', route);
}

type Drawn = { readonly way: readonly GeoPoint[]; readonly dots: readonly GeoPoint[] };

export function drawWay(map: Map, { way, dots }: Drawn): void {
  map.getSource<GeoJSONSource>(routeSource)?.setData(lineOf(way.length > 1 ? way : []));
  map.getSource<GeoJSONSource>(ends)?.setData(dotsOf(dots));
}
