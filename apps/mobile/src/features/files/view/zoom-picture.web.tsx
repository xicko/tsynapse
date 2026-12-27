import { t } from '@lingui/core/macro';
import { useState } from 'react';

import type { ZoomPictureProps } from './zoom-picture-props';

const scrolling = { position: 'absolute', inset: 0, overflow: 'auto', display: 'flex' } as const;
const plain = { margin: 'auto', padding: 0, border: 0, background: 'none' } as const;
const fitted = { display: 'block', maxWidth: '100vw', maxHeight: '100vh' } as const;
const whole = { display: 'block', maxWidth: 'none' } as const;

export function ZoomPicture({ address, label, onFailed, onShown }: ZoomPictureProps) {
  const [large, setLarge] = useState(false);
  return (
    <div style={scrolling}>
      <button
        type="button"
        aria-label={large ? t`Fit into the window` : t`Show in its own size`}
        style={{ ...plain, cursor: large ? 'zoom-out' : 'zoom-in' }}
        onClick={() => setLarge(!large)}
      >
        <img
          src={address}
          alt={label}
          draggable={false}
          style={large ? whole : fitted}
          onError={onFailed}
          onLoad={onShown}
        />
      </button>
    </div>
  );
}
