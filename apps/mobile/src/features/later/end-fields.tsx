import { t } from '@lingui/core/macro';
import { ChoiceGroup, SmoothHeight, Swap, TextField } from '@tsynapse/ui';
import { DateField } from '@tsynapse/ui/dates/date-field';

import type { Ending, LaterDraft, LaterField, LaterProblems } from './later-draft';
import { dateText } from './moments';

const endings = [
  { value: 'never', label: t`Until I stop it` },
  { value: 'date', label: t`Until a day` },
  { value: 'runs', label: t`A number of times` },
] as const satisfies readonly { readonly value: Ending; readonly label: string }[];

type EndFieldsProps = {
  readonly now: number;
  readonly draft: LaterDraft;
  readonly problems: LaterProblems;
  readonly onChange: (part: Partial<LaterDraft>, ...fields: readonly LaterField[]) => void;
};

export function EndFields({ now, draft, problems, onChange }: EndFieldsProps) {
  const { ending, endsOn, runs } = draft;
  return (
    <>
      <ChoiceGroup<Ending>
        label={t`How long`}
        choices={endings}
        selected={ending}
        onSelect={(value) => onChange({ ending: value }, 'endsOn', 'runs')}
      />
      <SmoothHeight>
        <Swap at={ending}>
          {ending === 'date' ? (
            <DateField
              label={t`Last day`}
              hint={t`Nothing goes out after this day.`}
              error={problems.endsOn}
              earliest={dateText(new Date(now))}
              value={endsOn || undefined}
              onChange={(day = '') => onChange({ endsOn: day }, 'endsOn')}
            />
          ) : null}
          {ending === 'runs' ? (
            <TextField
              label={t`How many times`}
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
