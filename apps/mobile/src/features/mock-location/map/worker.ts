import { getVersion, setWorkerUrl, type Map } from 'maplibre-gl';
import workerText from 'maplibre-gl/dist/maplibre-gl-csp-worker';

import { routeSource } from './way-layers';

const patience = 20_000;
const isBuilt = process.env.NODE_ENV === 'production';

if (workerText !== undefined) {
  setWorkerUrl(URL.createObjectURL(new Blob([workerText], { type: 'text/javascript' })));
} else if (isBuilt) {
  setWorkerUrl(`/_expo/static/map-worker-${getVersion()}.js`);
}

type Told = { readonly onStart: () => void; readonly onFail: () => void };

export function awaitWorker(map: Map, { onStart, onFail }: Told): () => void {
  const timer = setTimeout(onFail, patience);
  const reading = map.on('sourcedata', ({ sourceId, sourceDataType }) => {
    if (sourceId !== routeSource || sourceDataType !== 'metadata') return;
    clearTimeout(timer);
    reading.unsubscribe();
    onStart();
  });
  return () => clearTimeout(timer);
}
