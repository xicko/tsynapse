import { t } from '@lingui/core/macro';
import { BottomSheet, type Choice, ChoiceGroup, SheetButton, SheetButtons } from '@tsynapse/ui';
import { MomentSpanField } from '@tsynapse/ui/dates/moment-span-field';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { momentText } from '@/features/later/moments';
import { quickRanges } from '@/features/notifications/time-range';
import { useNow } from '@/time/use-now';

import { useFilterChoices } from './filter-choices';
import { everySession, type SessionFilter } from './session-filter';

const sheetId = 'session-filter-sheet';
const any = '';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'session-filter-sheet': SheetDefinition<{
      payload: { readonly filter: SessionFilter };
      returnValue: SessionFilter | undefined;
    }>;
  }
}

type OneOfProps = {
  readonly label: string;
  readonly all: string;
  readonly choices: readonly Choice<string>[];
  readonly selected: string | undefined;
  readonly onSelect: (value: string | undefined) => void;
};

function OneOf({ label, all, choices, selected, onSelect }: OneOfProps) {
  if (choices.length < 2 && !selected) return null;
  return (
    <ChoiceGroup
      label={label}
      choices={[{ value: any, label: all }, ...choices]}
      selected={selected ?? any}
      onSelect={(value) => onSelect(value === any ? undefined : value)}
    />
  );
}

export function SessionFilterSheet({ payload }: SheetProps<'session-filter-sheet'>) {
  const [filter, setFilter] = useState(payload?.filter ?? everySession);
  const { projects, agents, computers } = useFilterChoices(filter);
  const now = useNow();
  const change = (part: Partial<SessionFilter>) =>
    setFilter((current) => ({ ...current, ...part }));
  return (
    <BottomSheet id={sheetId} title={t`Filter`} inWideWindow="panel">
      <OneOf
        label={t`Project`}
        all={t`All projects`}
        choices={projects}
        selected={filter.projectId}
        onSelect={(projectId) => change({ projectId })}
      />
      <OneOf
        label={t`Agent`}
        all={t`All agents`}
        choices={agents}
        selected={filter.provider}
        onSelect={(provider) => change({ provider })}
      />
      <OneOf
        label={t`Computer`}
        all={t`All computers`}
        choices={computers}
        selected={filter.nodeId}
        onSelect={(nodeId) => change({ nodeId })}
      />
      <MomentSpanField
        label={t`Time range`}
        value={filter.time}
        latest={momentText(now)}
        quick={quickRanges(now)}
        onChange={(time) => change({ time })}
      />
      <SheetButtons>
        <SheetButton icon="takeBack" onPress={() => setFilter(everySession)}>
          {t`Reset`}
        </SheetButton>
        <SheetButton
          look="primary"
          icon="agree"
          onPress={() => void SheetManager.hide(sheetId, { payload: filter })}
        >
          {t`Apply`}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
