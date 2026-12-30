import { oneOff } from '@tsynapse/ui';
import { View } from 'react-native';
import { useTheme } from 'tamagui';

const height = oneOff(20, 'the conversation fades below its edges');
const edge = { position: 'absolute', left: 0, right: 0, height } as const;

export function SoftEnds() {
  const paper = useTheme().background.val;
  return (
    <>
      <View
        aria-hidden
        pointerEvents="none"
        style={{
          ...edge,
          top: 0,
          backgroundImage: `linear-gradient(to bottom, ${paper}, ${paper}00)`,
        }}
      />
      <View
        aria-hidden
        pointerEvents="none"
        style={{
          ...edge,
          bottom: 0,
          backgroundImage: `linear-gradient(to top, ${paper}, ${paper}00)`,
        }}
      />
    </>
  );
}
