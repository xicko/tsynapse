export const ruleKeys = {
  all: ['rules'],
  list: ['rules', 'list'],
  detail: (ruleId: string) => ['rules', 'detail', ruleId],
  runs: (ruleId: string) => ['rules', 'runs', ruleId],
  remove: ['rules', 'remove'],
} as const;
