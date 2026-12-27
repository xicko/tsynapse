import { useIsFocused } from 'expo-router';

import { useAppVisible } from '@/features/agents/sessions/use-app-visible';

export function useLooks(): boolean {
  const isVisible = useAppVisible();
  return useIsFocused() && isVisible;
}
