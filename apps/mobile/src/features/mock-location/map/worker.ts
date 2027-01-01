import { getVersion, setWorkerUrl, type Map } from 'maplibre-gl';

import { routeSource } from './way-layers';

const patience = 20_000;
const hasOwnFile = process.env.NODE_ENV === 'production' && window.location.protocol !== 'file:';

if (hasOwnFile) setWorkerUrl(`/_expo/static/map-worker-${getVersion()}.js`);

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
