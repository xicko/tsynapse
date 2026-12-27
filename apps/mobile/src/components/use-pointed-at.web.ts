import { useState } from 'react';

type PointedAt = { readonly shown: boolean; readonly watch: object };

export function usePointedAt(): PointedAt {
  const [over, setOver] = useState(false);
  const [focused, setFocused] = useState(false);
  return {
    shown: over || focused,
    watch: {
      onMouseEnter: () => setOver(true),
      onMouseLeave: () => setOver(false),
      onClick: () => setOver(true),
      onFocus: () => setFocused(true),
      onBlur: () => setFocused(false),
    },
  };
}
