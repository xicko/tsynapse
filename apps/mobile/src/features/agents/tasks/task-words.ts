import type { AgentTasks } from '@tsynapse/api';

export const howFar = ({ done, total }: AgentTasks): string => `${done} of ${total} done`;
