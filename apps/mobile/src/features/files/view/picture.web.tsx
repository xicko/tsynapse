import type { PictureProps } from './picture-props';

const filling = { position: 'absolute', inset: 0, width: '100%', height: '100%' } as const;

export function Picture({ address, label, fit, onFailed, onShown }: PictureProps) {
  return (
    <img
      src={address}
      alt={label}
      loading="lazy"
      decoding="async"
      draggable={false}
      style={{ ...filling, objectFit: fit }}
      onError={onFailed}
      onLoad={onShown}
    />
  );
}
