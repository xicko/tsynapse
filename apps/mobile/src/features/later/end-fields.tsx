import { ChoiceGroup, SmoothHeight, Swap, TextField } from '@tsynapse/ui';

import type { Ending, LaterDraft, LaterField, LaterProblems } from './later-draft';

const endings = [
  { value: 'never', label: 'Until I stop it' },
  { value: 'date', label: 'Until a day' },
  { value: 'runs', label: 'A number of times' },
] as const satisfies readonly { readonly value: Ending; readonly label: string }[];

type EndFieldsProps = {
  readonly draft: LaterDraft;
  readonly problems: LaterProblems;
  readonly onChange: (part: Partial<LaterDraft>, ...fields: readonly LaterField[]) => void;
};

export function EndFields({ draft, problems, onChange }: EndFieldsProps) {
  const { ending, endsOn, runs } = draft;
  return (
    <>
      <ChoiceGroup<Ending>
        label="How long"
        choices={endings}
        selected={ending}
        onSelect={(value) => onChange({ ending: value }, 'endsOn', 'runs')}
      />
      <SmoothHeight>
        <Swap at={ending}>
          {ending === 'date' ? (
            <TextField
              label="Last day"
              placeholder="2026-01-31"
              hint="Year, month and day. Nothing goes out after this day."
              error={problems.endsOn}
              value={endsOn}
              onChangeText={(text) => onChange({ endsOn: text }, 'endsOn')}
              maxLength={10}
              autoCorrect={false}
            />
          ) : null}
          {ending === 'runs' ? (
            <TextField
              label="How many times"
              error={problems.runs}
              value={runs}
              onChangeText={(text) => onChange({ runs: text }, 'runs')}
              inputMode="numeric"
              maxLength={4}
            />
          ) : null}
        </Swap>
      </SmoothHeight>
    </>
  );
}
