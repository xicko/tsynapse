import { useFocusEffect } from 'expo-router';
import { useCallback, useEffect } from 'react';
import { AppState } from 'react-native';

export function useOnLeave(onLeave: () => void) {
  useFocusEffect(useCallback(() => onLeave, [onLeave]));
  useEffect(() => {
    const subscription = AppState.addEventListener('change', (state) => {
      if (state === 'background') onLeave();
    });
    return () => subscription.remove();
  }, [onLeave]);
}
