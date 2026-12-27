import { Platform, useWindowDimensions } from 'react-native';

const dialogsFrom = 700;

export function useShowsDialogs(): boolean {
  const { width } = useWindowDimensions();
  return Platform.OS === 'web' && width >= dialogsFrom;
}

export function useSheetScrollLimit(shareOfWindow = 0.6): number | undefined {
  const { height } = useWindowDimensions();
  return Platform.OS === 'web' ? undefined : height * shareOfWindow;
}
