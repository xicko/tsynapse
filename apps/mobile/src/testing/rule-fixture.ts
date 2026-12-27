import type { Rule, RuleRun } from '@tsynapse/api';

export function createRule(overrides: Partial<Rule> = {}): Rule {
  return {
    id: 'arrive',
    name: 'Arrive',
    trigger: { kind: 'home', deviceId: 'phone' },
    triggerName: 'phone',
    actions: [{ kind: 'wake', deviceId: 'desk', targetName: 'desk' }],
    mostPerHour: 6,
    enabled: true,
    createdAt: '2026-01-02T03:04:05Z',
    ...overrides,
  };
}

export function createRuleRun(overrides: Partial<RuleRun> = {}): RuleRun {
  return {
    id: 'run',
    state: 'done',
    message: 'Waking desk',
    at: '2026-01-02T03:04:05Z',
    ...overrides,
  };
}
