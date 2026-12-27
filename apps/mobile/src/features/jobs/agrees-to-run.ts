import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

export async function agreesToRun({ name, parameters }: Job): Promise<boolean> {
  const { command } = parameters;
  if (!command?.asksFirst) return true;
  return confirm({
    title: t`Run ${name}?`,
    message: command.line,
    confirmLabel: t`Run`,
    icon: 'run',
    because: 'lost',
  });
}
