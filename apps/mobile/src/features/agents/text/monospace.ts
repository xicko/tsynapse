import { Platform } from 'react-native';

const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", monospace',
});

export const codeStyle = { fontFamily: monospace, writingDirection: 'ltr' } as const;
