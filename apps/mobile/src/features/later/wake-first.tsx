import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

type WakeFirstProps = {
  readonly shown: boolean;
  readonly wakes: boolean;
  readonly onChange: (wakes: boolean) => void;
};

export function WakeFirst({ shown, wakes, onChange }: WakeFirstProps) {
  return (
    <Reveal open={shown} follows inGap="$4">
      <Group>
        <SwitchRow
          label="Wake the computer first"
          hint="When it is off at that time"
          value={wakes}
          onChange={onChange}
        />
      </Group>
    </Reveal>
  );
}
