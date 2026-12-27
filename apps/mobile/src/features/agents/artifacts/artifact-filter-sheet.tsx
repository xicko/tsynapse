import { t } from '@lingui/core/macro';
import { BottomSheet, ChoiceGroup, SheetButton, SheetButtons } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { revealHidden } from '@/components/plain-text';
import { useTellMissing } from '@/queries/missing-parts';

import { useProjects } from '../projects/project-queries';
import { isLoneSession } from '../projects/project-words';

import { kindChoices, type ArtifactFilter } from './artifact-choice';

const sheetId = 'artifact-filter-sheet';
const anyProject = '';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'artifact-filter-sheet': SheetDefinition<{
      payload: { readonly filter: ArtifactFilter };
      returnValue: ArtifactFilter | undefined;
    }>;
  }
}

export function ArtifactFilterSheet({ payload }: SheetProps<'artifact-filter-sheet'>) {
  const [{ kind, project }, setFilter] = useState(payload?.filter ?? {});
  const query = useProjects();
  const { data } = query;
  useTellMissing(query, t`projects`);
  const listed = (data ?? []).filter((one) => !isLoneSession(one) || one.id === project?.id);
  const projects = project && !listed.some(({ id }) => id === project.id) ? [project] : [];
  const known = [...projects, ...listed].sort((left, right) => left.name.localeCompare(right.name));
  return (
    <BottomSheet id={sheetId} title={t`Filter`} inWideWindow="panel">
      <ChoiceGroup
        label={t`Kind`}
        choices={kindChoices}
        selected={kind ?? 'any'}
        onSelect={(chosen) => setFilter({ project, kind: chosen === 'any' ? undefined : chosen })}
      />
      {known.length > 0 ? (
        <ChoiceGroup
          label={t`Project`}
          choices={[
            { value: anyProject, label: t`All projects` },
            ...known.map(({ id, name }) => ({ value: id, label: revealHidden(name) })),
          ]}
          selected={project?.id ?? anyProject}
          onSelect={(id) => setFilter({ kind, project: known.find((one) => one.id === id) })}
        />
      ) : null}
      <SheetButtons>
        <SheetButton icon="takeBack" onPress={() => setFilter({})}>
          {t`Reset`}
        </SheetButton>
        <SheetButton
          look="primary"
          icon="agree"
          onPress={() => void SheetManager.hide(sheetId, { payload: { kind, project } })}
        >
          {t`Apply`}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
