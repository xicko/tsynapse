import { View as Group } from 'react-native';
import { View } from 'tamagui';

type ProgressBarProps = {
  readonly label: string;
  readonly percent: number;
  readonly quiet?: boolean;
};

export function ProgressBar({ label, percent, quiet = false }: ProgressBarProps) {
  return (
    <Group
      accessible
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
    >
      <View height={6} rounded={3} overflow="hidden" bg="$control">
        <View
          height={6}
          rounded={3}
          width={`${percent}%`}
          bg={quiet ? '$borderStrong' : '$accent'}
        />
      </View>
    </Group>
  );
}
