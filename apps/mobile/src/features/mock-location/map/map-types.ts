import type { DOMProps } from 'expo/dom';

import type { Movement, Repeat } from '../movement';
import type { GeoPoint } from '@tsynapse/api';

export type MapColors = {
  readonly ground: string;
  readonly built: string;
  readonly green: string;
  readonly water: string;
  readonly road: string;
  readonly roadEdge: string;
  readonly smallRoad: string;
  readonly rail: string;
  readonly border: string;
  readonly name: string;
  readonly quietName: string;
  readonly waterName: string;
  readonly route: string;
  readonly onRoute: string;
  readonly edge: string;
};

export type MapRoom = {
  readonly top: number;
  readonly right: number;
  readonly bottom: number;
  readonly left: number;
};

export type MapSight = { readonly center: GeoPoint; readonly zoom: number };

export type MapAim = { readonly turn: number; readonly points: readonly GeoPoint[] };

export type MapProblem = 'no-graphics' | 'unreachable' | 'not-started';

export type MapPiece = string | ArrayBuffer;

export type MapWords = { readonly map: string; readonly point: string; readonly phone: string };

export type MapViewProps = {
  readonly words: MapWords;
  readonly colors: MapColors;
  readonly room: MapRoom;
  readonly begin: MapSight;
  readonly aim: MapAim;
  readonly points: readonly GeoPoint[];
  readonly chosen: number | undefined;
  readonly road: readonly GeoPoint[] | undefined;
  readonly repeat: Repeat;
  readonly movement: Movement | undefined;
  readonly clockAhead: number;
  readonly readPiece: (address: string) => Promise<MapPiece>;
  readonly onReady: () => void;
  readonly onProblem: (problem: MapProblem) => void;
  readonly onPress: (point: GeoPoint) => void;
  readonly onChoose: (index: number) => void;
  readonly onMove: (index: number, point: GeoPoint) => void;
  readonly onSight: (sight: MapSight) => void;
  readonly dom?: DOMProps;
};
