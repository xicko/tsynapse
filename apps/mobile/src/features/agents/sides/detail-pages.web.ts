import { whenLoaded } from '@tsynapse/ui';

export const ApprovalPage = whenLoaded(
  async () => (await import('../approvals/approval-screen')).ApprovalPage,
);
export const ConversationPage = whenLoaded(
  async () => (await import('../conversations/conversation-screen')).ConversationPage,
);
export const HelperPage = whenLoaded(
  async () => (await import('../helpers/helper-screen')).HelperPage,
);
export const ProjectPage = whenLoaded(
  async () => (await import('../projects/project-screen')).ProjectPage,
);
export const PullPage = whenLoaded(async () => (await import('../pulls/pull-screen')).PullPage);
export const PullsPage = whenLoaded(async () => (await import('../pulls/pulls-screen')).PullsPage);
export const SessionPage = whenLoaded(
  async () => (await import('../sessions/session-screen')).SessionPage,
);
