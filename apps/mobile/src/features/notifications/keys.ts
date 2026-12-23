export const notificationKeys = {
  lists: ['notifications', 'list'],
  list: (filter: object) => ['notifications', 'list', filter],
  remove: (notificationId: string) => ['notifications', 'remove', notificationId],
  senders: ['notifications', 'senders'],
  rules: ['notifications', 'rules'],
  removeRule: (ruleId: string) => ['notifications', 'remove-rule', ruleId],
} as const;
