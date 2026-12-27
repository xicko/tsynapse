import { focusRing } from './focus-ring';

export const typedLook = { fontSize: '$4', focusVisibleStyle: focusRing } as const;

export function fieldEdge(isWrong: boolean) {
  const borderColor = isWrong ? '$danger' : '$borderColor';
  return { borderWidth: '$line.hairline', borderColor, hoverStyle: { borderColor } } as const;
}
