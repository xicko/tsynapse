import { Marker, type Map } from 'maplibre-gl';

import type { GeoPoint } from '@tsynapse/api';

import { numberedMark } from './marks';

type Events = {
  readonly nameOf: (index: number) => string;
  readonly onChoose: (index: number) => void;
  readonly onDrag: (points: readonly GeoPoint[]) => void;
  readonly onMove: (index: number, point: GeoPoint) => void;
};

type NumberedPoints = {
  readonly show: (points: readonly GeoPoint[], chosen: number | undefined) => void;
  readonly dispose: () => void;
};

const keySteps: Readonly<Record<string, readonly [number, number]>> = {
  ArrowUp: [0, -8],
  ArrowDown: [0, 8],
  ArrowLeft: [-8, 0],
  ArrowRight: [8, 0],
};

const pointOf = (marker: Marker): GeoPoint => {
  const { lat, lng } = marker.getLngLat().wrap();
  return { latitude: lat, longitude: lng };
};

export function createNumberedPoints(map: Map, events: Events): NumberedPoints {
  const markers: Marker[] = [];

  const add = (index: number, { latitude, longitude }: GeoPoint) => {
    const element = numberedMark(events.nameOf(index));
    const marker = new Marker({ element, draggable: true })
      .setLngLat([longitude, latitude])
      .addTo(map);
    const isMoved = () => events.onMove(index, pointOf(marker));
    element.addEventListener('click', (event) => {
      event.stopPropagation();
      events.onChoose(index);
    });
    element.addEventListener('keydown', (event) => {
      const step = keySteps[event.key];
      if (!step) return;
      event.preventDefault();
      event.stopPropagation();
      const { x, y } = map.project(marker.getLngLat());
      marker.setLngLat(map.unproject([x + step[0], y + step[1]]));
      isMoved();
    });
    marker.on('drag', () => events.onDrag(markers.map(pointOf)));
    marker.on('dragend', isMoved);
    markers.push(marker);
  };

  return {
    show: (points, chosen) => {
      for (const marker of markers.splice(points.length)) marker.remove();
      points.forEach((point, index) => {
        const marker = markers[index];
        if (marker) marker.setLngLat([point.longitude, point.latitude]);
        else add(index, point);
      });
      markers.forEach((marker, index) => {
        const { dataset, firstElementChild } = marker.getElement();
        dataset.chosen = String(index === chosen);
        if (firstElementChild)
          firstElementChild.textContent = points.length > 1 ? `${index + 1}` : '';
      });
    },
    dispose: () => {
      for (const marker of markers.splice(0)) marker.remove();
    },
  };
}
