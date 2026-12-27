import type {
  AgentOpenPullRequest,
  AgentPullRequestAnswer,
  AgentWholePullRequest,
} from '@tsynapse/api';

export function pull(
  number: number,
  fields: Partial<AgentOpenPullRequest> = {},
): AgentOpenPullRequest {
  return {
    number,
    title: `Change ${number}`,
    url: `https://github.com/someone/shop/pull/${number}`,
    state: 'open',
    draft: false,
    conflicts: false,
    base: 'main',
    branch: `change-${number}`,
    author: 'someone',
    changedAt: new Date().toISOString(),
    added: 20,
    removed: 4,
    checks: { passed: 3, failed: 0, running: 0 },
    ...fields,
  };
}

export function wholePull(fields: Partial<AgentWholePullRequest> = {}): AgentWholePullRequest {
  return {
    ...pull(12),
    head: 'abc',
    files: 0,
    runs: [],
    commits: [],
    commitsInAll: 0,
    comments: [],
    commentsInAll: 0,
    public: false,
    merge: { method: 'merge' },
    ...fields,
  };
}

export const answered = (
  pullRequest: AgentWholePullRequest,
  more: Partial<AgentPullRequestAnswer> = {},
): AgentPullRequestAnswer => ({
  nodeId: 'desk',
  directory: '/home/me/projects',
  mayChange: false,
  pullRequest,
  ...more,
});
