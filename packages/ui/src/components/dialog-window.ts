import { Platform, useWindowDimensions } from 'react-native';

const dialogsFrom = 700;

export function useShowsDialogs(): boolean {
  const { width } = useWindowDimensions();
  return Platform.OS === 'web' && width >= dialogsFrom;
}
