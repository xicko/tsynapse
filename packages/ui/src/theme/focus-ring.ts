export const focusRing = {
  outlineColor: '$outlineColor',
  outlineStyle: 'solid',
  outlineWidth: 2,
  outlineOffset: -2,
} as const;

export const focusRingOutside = { ...focusRing, outlineOffset: 2 } as const;
