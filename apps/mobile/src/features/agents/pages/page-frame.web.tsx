import { useEffect, useEffectEvent, useRef } from 'react';

import { useHub } from '@/hub/hub-session';

import { framedAddress } from './page-address';
import type { PageFrameProps } from './page-frame-props';
import { offeredBy } from './reply';

const wholeRoom = { display: 'block', width: '100%', height: '100%', border: 0 } as const;

export function PageFrame({ pageId, title, onOffered }: PageFrameProps) {
  const { hubUrl } = useHub();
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
      src={framedAddress(hubUrl, pageId)}
      style={wholeRoom}
    />
  );
}
