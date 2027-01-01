import type { GeoPoint } from '@tsynapse/api';
import { LngLatBounds, Map as LibreMap } from 'maplibre-gl';
import { shallow } from 'zustand/shallow';

import { retryDelay } from '@/hub/retry-delay';

import { isSameMovement, wayOf } from '../movement';

import type { MapProblem, MapRoom, MapViewProps } from './map-types';
import { createMovingMark } from './moving-mark';
import { createNumberedPoints } from './numbered-points';
import { paintMap } from './paint';
import { openPieces } from './pieces';
import { addWay, drawWay, paintWay } from './way-layers';
import { awaitWorker } from './worker';

const closest = 18;
const closeEnough = 15;
const fromTheEdge = 48;
const flySpeed = 1.8;
const calmAfter = 60_000;

type Shown = Omit<MapViewProps, 'dom'>;
type Told = Pick<
  MapViewProps,
  'readPiece' | 'onReady' | 'onProblem' | 'onPress' | 'onChoose' | 'onMove' | 'onSight'
>;

export type DrawnMap = {
  readonly show: (next: Shown) => void;
  readonly dispose: () => void;
};

const lngLat = ({ latitude, longitude }: GeoPoint): [number, number] => [longitude, latitude];

function withEdge({ top, right, bottom, left }: MapRoom): MapRoom {
  return {
    top: top + fromTheEdge,
    right: right + fromTheEdge,
    bottom: bottom + fromTheEdge,
    left: left + fromTheEdge,
  };
}

function boundsOf(points: readonly GeoPoint[]): LngLatBounds {
  return points.reduce((bounds, point) => bounds.extend(lngLat(point)), new LngLatBounds());
}

function middleOf(host: HTMLElement, room: MapRoom): [number, number] {
  return [(room.left - room.right) / 2, (room.top - room.bottom) / 2];
}

export function createMap(host: HTMLElement, first: Shown, told: Told): DrawnMap {
  const { begin, words } = first;
  const problem = (kind: MapProblem) => told.onProblem(kind);
  const pieces = openPieces(told.readPiece);
  const map = new LibreMap({
    container: host,
    style: pieces.style,
    center: lngLat(begin.center),
    zoom: begin.zoom,
    maxZoom: closest,
    maxPitch: 0,
    dragRotate: false,
    pitchWithRotate: false,
    doubleClickZoom: false,
    attributionControl: false,
    validateStyle: false,
    locale: { 'Map.Title': words.map },
  });
  map.touchZoomRotate.disableRotation();
  map.keyboard.disableRotation();

  let shown = first;
  let isReady = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let failures = 0;
  let triedAt = 0;
  let stopWaiting: (() => void) | undefined;
  const mark = createMovingMark(map, words.phone);
  const drawStraight = (points: readonly GeoPoint[]) =>
    drawWay(map, { way: wayOf(points, shown.repeat), dots: [] });
  const numbered = createNumberedPoints(map, {
    nameOf: (index) => `${words.point} ${index + 1}`,
    onChoose: (index) => told.onChoose(index),
    onDrag: drawStraight,
    onMove: (index, point) => told.onMove(index, point),
  });

  const keepInSight = (point: GeoPoint | undefined, room: MapRoom) => {
    if (!point) return;
    const { x, y } = map.project(lngLat(point));
    const { clientWidth, clientHeight } = host;
    const edge = withEdge(room);
    const beyond = (at: number, least: number, most: number) =>
      at < least ? at - least : at > most ? at - most : 0;
    const right = beyond(x, edge.left, clientWidth - edge.right);
    const down = beyond(y, edge.top, clientHeight - edge.bottom);
    if (right !== 0 || down !== 0) map.panBy([right, down]);
  };

  const aimAt = (points: readonly GeoPoint[], room: MapRoom) => {
    const [only] = points;
    if (!only) return;
    if (points.length === 1) {
      const zoom = Math.max(map.getZoom(), closeEnough);
      map.flyTo({ center: lngLat(only), zoom, offset: middleOf(host, room), speed: flySpeed });
      return;
    }
    map.fitBounds(boundsOf(points), {
      padding: withEdge(room),
      maxZoom: closeEnough + 1,
      speed: flySpeed,
    });
  };

  const draw = (before: Shown | undefined) => {
    const { points, chosen, road, repeat, movement, clockAhead, room, aim } = shown;
    const line = road ?? points;
    const ends = points.length === 0 && line.length > 1 ? [line[0], line.at(-1)] : [];
    drawWay(map, { way: wayOf(line, repeat), dots: ends.flatMap((end) => end ?? []) });
    numbered.show(points, chosen);
    if (!before || !isSameMovement(before.movement, movement)) mark.follow(movement, clockAhead);
    if (!before || before.aim.turn !== aim.turn) aimAt(aim.points, room);
    else if (map.isMoving() && !shallow(before.room, room)) aimAt(aim.points, room);
    else if (before.points.length !== points.length || !shallow(before.room, room)) {
      keepInSight(points.at(-1), room);
    }
  };

  map.on('style.load', () => {
    stopWaiting = awaitWorker(map, {
      onStart: told.onReady,
      onFail: () => problem('not-started'),
    });
    paintMap(map, shown.colors);
    addWay(map, shown.colors);
    draw(undefined);
    isReady = true;
  });
  map.on('click', ({ lngLat: at }) => {
    const { lat, lng } = at.wrap();
    told.onPress({ latitude: lat, longitude: lng });
  });
  map.on('moveend', () => {
    const { lat, lng } = map.getCenter().wrap();
    told.onSight({ center: { latitude: lat, longitude: lng }, zoom: map.getZoom() });
  });
  map.on('error', () => {
    if (!isReady) problem('unreachable');
    else if (timer === undefined) {
      failures = Date.now() - triedAt > calmAfter ? 1 : failures + 1;
      timer = setTimeout(() => {
        timer = undefined;
        triedAt = Date.now();
        for (const id of Object.keys(map.getStyle().sources)) map.refreshTiles(id);
      }, retryDelay(failures));
    }
  });

  return {
    show: (next) => {
      const before = shown;
      shown = next;
      if (!isReady) return;
      if (!shallow(before.colors, next.colors)) {
        paintMap(map, next.colors);
        paintWay(map, next.colors);
      }
      draw(before);
    },
    dispose: () => {
      clearTimeout(timer);
      stopWaiting?.();
      mark.dispose();
      numbered.dispose();
      map.remove();
      pieces.close();
    },
  };
}
