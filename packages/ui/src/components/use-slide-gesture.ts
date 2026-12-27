import { useExclusiveGestures, usePanGesture, useTapGesture } from 'react-native-gesture-handler';

const sidewaysAfter = 4;
const upOrDownAfter = 10;

type SlideOnTheUiThread = {
  readonly testID?: string | undefined;
  readonly disabled: boolean;
  readonly onMove: (x: number) => void;
  readonly onEnd: (x: number) => void;
  readonly onCancel: () => void;
};

export function useSlideGesture({ testID, disabled, onMove, onEnd, onCancel }: SlideOnTheUiThread) {
  const pan = usePanGesture({
    enabled: !disabled,
    testID,
    activeOffsetX: [-sidewaysAfter, sidewaysAfter],
    failOffsetY: [-upOrDownAfter, upOrDownAfter],
    onUpdate: ({ x }) => onMove(x),
    onDeactivate: ({ x, canceled }) => {
      if (canceled) onCancel();
      else onEnd(x);
    },
  });
  const tap = useTapGesture({ enabled: !disabled, onActivate: ({ x }) => onEnd(x) });
  return useExclusiveGestures(pan, tap);
}
