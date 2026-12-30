import { useCallback } from 'react';

import type { PictureProps } from './picture-props';

const filling = { position: 'absolute', inset: 0, width: '100%', height: '100%' } as const;
const nearby = { rootMargin: '400px', scrollMargin: '400px' };

function loadNearby(image: HTMLImageElement, address: string): () => void {
  const isLoading = () => image.hasAttribute('src') && !image.complete;
  const watcher = new IntersectionObserver((changes) => {
    const isNear = changes.at(-1)?.isIntersecting === true;
    if (isNear && !image.hasAttribute('src')) image.src = address;
    if (!isNear && isLoading()) image.removeAttribute('src');
  }, nearby);
  watcher.observe(image);
  return () => {
    watcher.disconnect();
    image.removeAttribute('src');
  };
}

export function Picture({ address, label, fit, onFailed, onShown }: PictureProps) {
  const loading = useCallback((image: HTMLImageElement) => loadNearby(image, address), [address]);
  return (
    <img
      ref={loading}
      alt={label}
      decoding="async"
      draggable={false}
      style={{ ...filling, objectFit: fit }}
      onError={onFailed}
      onLoad={onShown}
    />
  );
}
