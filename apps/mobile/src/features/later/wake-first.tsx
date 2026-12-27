import { Group, Reveal, SwitchRow } from '@tsynapse/ui';

type WakeFirstProps = {
  readonly shown: boolean;
  readonly hint?: string;
  readonly wakes: boolean;
  readonly onChange: (wakes: boolean) => void;
};

const atItsTime = 'When it is off at that time';

export function WakeFirst({ shown, hint = atItsTime, wakes, onChange }: WakeFirstProps) {
  return (
    <Reveal open={shown} follows inGap="$4">
      <Group>
        <SwitchRow
          label="Wake it first"
          icon="power"
          hint={hint}
          value={wakes}
          onChange={onChange}
        />
      </Group>
    </Reveal>
  );
}
