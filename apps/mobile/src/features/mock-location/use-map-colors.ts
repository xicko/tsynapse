import { useTheme, useThemeName } from 'tamagui';

import type { MapColors } from './map/map-types';

export function useMapColors(): MapColors {
  const theme = useTheme();
  const road = useThemeName().startsWith('dark') ? theme.control.val : theme.surface.val;
  return {
    ground: theme.background.val,
    built: theme.inset.val,
    green: theme.successBorder.val,
    water: theme.infoBorder.val,
    road,
    roadEdge: theme.borderColor.val,
    smallRoad: road,
    rail: theme.borderButton.val,
    border: theme.borderStrong.val,
    name: theme.color.val,
    quietName: theme.textMuted.val,
    waterName: theme.infoText.val,
    route: theme.accent.val,
    onRoute: theme.onAccent.val,
    edge: theme.surface.val,
  };
}
