import { t } from '@lingui/core/macro';
import type { AgentTemplate } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';

import { targetLimit, targetsOf, type Choices } from '../choices';
import type { LastStart } from '../last-start-store';

import { leftOut, settingsWith } from './template-parts';
import { useDeleteTemplate, useTemplates } from './template-queries';
import { openTemplate } from './template-sheet';

type Form = {
  readonly text: string;
  readonly setText: (text: string) => void;
  readonly settings: LastStart;
  readonly replaceAll: (settings: LastStart) => void;
};

type ToSave = {
  readonly how: Pick<AgentTemplate, 'approvalPolicy' | 'planFirst'>;
  readonly choices: Choices;
  readonly leavesOut: boolean;
};

export function useTemplate({ text, setText, settings, replaceAll }: Form) {
  const { items, known } = useTemplates();
  const remove = useDeleteTemplate();
  const [chosenId, setChosenId] = useState<string>();
  const chosen = items.find(({ id }) => id === chosenId);

  const use = (id: string) => {
    const template = items.find((one) => one.id === id);
    if (!template) return;
    const { prompt = '', name } = template;
    const losesText = prompt !== '' && ![prompt, chosen?.prompt ?? '', ''].includes(text.trim());
    replaceAll(settingsWith(template, settings));
    if (prompt !== '') setText(prompt);
    setChosenId(id);
    if (!losesText) return;
    showToast({
      title: t`${name} replaced your text`,
      action: {
        label: t`Undo`,
        onPress: () => {
          setText(text);
          replaceAll(settings);
          setChosenId(chosenId);
        },
      },
    });
  };

  const save = ({ how, choices, leavesOut }: ToSave) => {
    const targets = [...targetsOf(choices), ...leftOut(chosen, settings.choices, choices)];
    if (text.trim() === '' && targets.length === 0) {
      showToast({
        title: t`Nothing to save yet`,
        message: t`Write a text or pick a folder first.`,
        tone: 'error',
      });
      return;
    }
    if (targets.length > targetLimit) {
      showToast({ title: t`Pick at most ${targetLimit} folders at a time.`, tone: 'error' });
      return;
    }
    openTemplate({
      name: chosen?.name ?? '',
      content: { ...how, prompt: text, targets },
      leavesOut,
      onSaved: ({ id }) => setChosenId(id),
    });
  };

  return {
    items,
    known,
    chosen,
    use,
    save,
    remove: () => {
      if (chosen) remove(chosen);
    },
  };
}
