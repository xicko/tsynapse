import type { Map } from 'maplibre-gl';

import type { MapColors } from './map-types';

type Paint = Readonly<Record<string, string | number>>;
type Rule = readonly [layers: RegExp, paint: (colors: MapColors) => Paint];

const faint = { border: 0.55, water: 0.55, green: 0.35 } as const;

const rules: readonly Rule[] = [
  [/^background$/, ({ ground }) => ({ 'background-color': ground })],
  [
    /^(park|landcover_wood)$/,
    ({ green }) => ({ 'fill-color': green, 'fill-opacity': faint.green }),
  ],
  [/^landcover_/, ({ built }) => ({ 'fill-color': built })],
  [/^landuse_residential$/, ({ built }) => ({ 'fill-color': built })],
  [/^water$/, ({ water }) => ({ 'fill-color': water, 'fill-opacity': faint.water })],
  [/^waterway$/, ({ water }) => ({ 'line-color': water, 'line-opacity': faint.water })],
  [
    /^building$/,
    ({ built, roadEdge }) => ({ 'fill-color': built, 'fill-outline-color': roadEdge }),
  ],
  [/^aeroway-area$|^road_area_pier$/, ({ built }) => ({ 'fill-color': built })],
  [/^aeroway-|^road_pier$/, ({ built }) => ({ 'line-color': built })],
  [/_casing$/, ({ roadEdge }) => ({ 'line-color': roadEdge })],
  [/^highway_(path|minor)$/, ({ smallRoad }) => ({ 'line-color': smallRoad })],
  [/_dashline$/, ({ ground }) => ({ 'line-color': ground })],
  [/^railway/, ({ rail }) => ({ 'line-color': rail })],
  [/_subtle$/, ({ roadEdge }) => ({ 'line-color': roadEdge })],
  [/^(highway|tunnel)_/, ({ road }) => ({ 'line-color': road })],
  [/^boundary_/, ({ border }) => ({ 'line-color': border, 'line-opacity': faint.border })],
  [/^water(way|_name)_/, ({ waterName }) => ({ 'text-color': waterName, 'text-halo-width': 0 })],
  [
    /^label_(city|town|country)/,
    ({ name, ground }) => ({ 'text-color': name, 'text-halo-color': ground }),
  ],
  [
    /^(label_|highway-name|airport)/,
    ({ quietName, ground }) => ({ 'text-color': quietName, 'text-halo-color': ground }),
  ],
];

const left = /shield/;
const city = /^label_city/;
const cityUntil = 12;

export function paintMap(map: Map, colors: MapColors): void {
  for (const { id } of map.getStyle().layers) {
    const paint = rules.find(([layers]) => layers.test(id))?.[1](colors) ?? {};
    for (const [property, value] of Object.entries(paint))
      map.setPaintProperty(id, property, value);
    if (city.test(id)) map.setLayerZoomRange(id, 0, cityUntil);
    if (left.test(id)) map.setLayoutProperty(id, 'visibility', 'none');
  }
}
