import { useState } from 'react';

type PointedAt = { readonly shown: boolean; readonly watch: object };

const canPoint = () => window.matchMedia('(hover: hover)').matches;

export function usePointedAt(): PointedAt {
  const [over, setOver] = useState(false);
  const [focused, setFocused] = useState(false);
  return {
    shown: over || focused || !canPoint(),
    watch: {
      onMouseEnter: () => setOver(true),
      onMouseLeave: () => setOver(false),
      onFocus: () => setFocused(true),
      onBlur: () => setFocused(false),
    },
  };
}
