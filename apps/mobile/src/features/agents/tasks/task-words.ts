import { t } from '@lingui/core/macro';
import type { AgentTasks } from '@tsynapse/api';

export const howFar = ({ done, total }: AgentTasks): string => t`${done} of ${total} done`;
