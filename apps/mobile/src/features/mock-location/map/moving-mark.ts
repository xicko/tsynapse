import { Marker, type Map } from 'maplibre-gl';

import { followerOf, type Follow, type Movement } from '../movement';

import { phoneMark } from './marks';

const smallestStep = 0.25;
const slowest = 1000;
const nearby = 1;

type MovingMark = {
  readonly follow: (movement: Movement | undefined, clockAhead: number) => void;
  readonly dispose: () => void;
};

export function createMovingMark(map: Map, label: string): MovingMark {
  const { element, turn } = phoneMark(label);
  const marker = new Marker({ element, subpixelPositioning: true });
  let position: Follow = () => undefined;
  let ahead = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let frame = 0;

  const rest = () => {
    clearTimeout(timer);
    cancelAnimationFrame(frame);
  };

  const pixelsPerSecond = (latitude: number, metersPerSecond: number) => {
    const at = map.project([0, latitude]);
    const beside = map.unproject([at.x + nearby, at.y]);
    const metersPerPixel = beside.distanceTo(map.unproject(at)) / nearby;
    return metersPerSecond / metersPerPixel;
  };

  const step = () => {
    const now = position(Date.now() + ahead);
    if (!now) return;
    marker.setLngLat([now.longitude, now.latitude]);
    turn(now.isAtEnd ? undefined : now.bearing);
    if (now.metersPerSecond === 0) return;
    const wait = (smallestStep / pixelsPerSecond(now.latitude, now.metersPerSecond)) * 1000;
    timer = setTimeout(
      () => {
        frame = requestAnimationFrame(step);
      },
      Math.min(slowest, wait),
    );
  };

  return {
    follow: (movement, clockAhead) => {
      rest();
      ahead = clockAhead;
      if (!movement || movement.points.length === 0) {
        marker.remove();
        return;
      }
      position = followerOf(movement);
      step();
      marker.addTo(map);
    },
    dispose: () => {
      rest();
      marker.remove();
    },
  };
}
