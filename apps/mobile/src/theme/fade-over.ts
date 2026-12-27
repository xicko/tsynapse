import { tsynapseNative } from 'tsynapse-native';

export function fadeOver(change: () => void) {
  if (tsynapseNative.look) void tsynapseNative.look.fadeOutPicture().then(change, change);
  else change();
}
