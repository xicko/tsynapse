import { whenLoaded } from '@tsynapse/ui';

export const ChangesPage = whenLoaded(
  async () => (await import('../changes/changes-screen')).ChangesPage,
);
export const PageOfAgent = whenLoaded(
  async () => (await import('../pages/page-screen')).PageOfAgent,
);
export const TerminalBeside = whenLoaded(
  async () => (await import('./terminal-beside')).TerminalBeside,
);
