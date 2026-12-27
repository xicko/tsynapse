import { useEffect, useEffectEvent, useRef } from 'react';

import { useHubAddress } from '@/hub/use-hub-address';

import { framedAddress } from './page-place';
import type { PageFrameProps } from './page-frame-props';
import { NoisyPage } from './noisy-page';
import { useOffers } from './use-offers';

const wholeRoom = { display: 'block', width: '100%', height: '100%', border: 0 } as const;

export function PageFrame({ place, title, onOffered, onState }: PageFrameProps) {
  const hubAddress = useHubAddress();
  const frame = useRef<HTMLIFrameElement>(null);
  const { hear, isNoisy, listenAgain } = useOffers(onOffered);

  const hearFrame = useEffectEvent(({ source, data }: MessageEvent<unknown>) => {
    if (source && source === frame.current?.contentWindow) hear(data);
  });

  useEffect(() => {
    const listen = (event: MessageEvent<unknown>) => hearFrame(event);
    window.addEventListener('message', listen);
    return () => window.removeEventListener('message', listen);
  }, []);

  if (isNoisy) return <NoisyPage onRetry={listenAgain} />;
  return (
    <iframe
      ref={frame}
      title={title}
      sandbox="allow-scripts"
      src={framedAddress(hubAddress, place)}
      style={wholeRoom}
      onLoad={() => onState?.('shown')}
    />
  );
}
