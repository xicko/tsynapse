import { Platform } from 'react-native';

type PressEvent = { readonly type: string; readonly preventDefault: () => void };

const keepsFocus = {
  onMouseDown: (event: PressEvent) => {
    if (event.type === 'mousedown') event.preventDefault();
  },
};

export const keepFocus = Platform.OS === 'web' ? keepsFocus : {};
