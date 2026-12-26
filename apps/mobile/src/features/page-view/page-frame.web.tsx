import { useEffect, useEffectEvent, useRef } from 'react';

import { useHubAddress } from '@/hub/use-hub-address';

import { framedAddress } from './page-place';
import type { PageFrameProps } from './page-frame-props';
import { offeredBy } from './offered';

const wholeRoom = { display: 'block', width: '100%', height: '100%', border: 0 } as const;

export function PageFrame({ place, title, onOffered }: PageFrameProps) {
  const hubAddress = useHubAddress();
  const frame = useRef<HTMLIFrameElement>(null);

  const hear = useEffectEvent(({ source, data }: MessageEvent<unknown>) => {
    if (!source || source !== frame.current?.contentWindow) return;
    const text = offeredBy(data);
    if (text !== undefined) onOffered(text);
  });

  useEffect(() => {
    const listen = (event: MessageEvent<unknown>) => hear(event);
    window.addEventListener('message', listen);
    return () => window.removeEventListener('message', listen);
  }, []);

  return (
    <iframe
      ref={frame}
      title={title}
      sandbox="allow-scripts"
      src={framedAddress(hubAddress, place)}
      style={wholeRoom}
    />
  );
}
