import { Platform } from 'react-native';

const keepsFocus = {
  onMouseDown: (event: { preventDefault: () => void }) => event.preventDefault(),
};

export const keepFocus = Platform.OS === 'web' ? keepsFocus : {};
