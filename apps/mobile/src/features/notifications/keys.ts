export const notificationKeys = {
  lists: ['notifications', 'list'],
  list: (filter: object) => ['notifications', 'list', filter],
  detail: (notificationId: string) => ['notifications', 'detail', notificationId],
  remove: (notificationId: string) => ['notifications', 'remove', notificationId],
  putAway: ['notifications', 'put-away'],
  senders: ['notifications', 'senders'],
  rules: ['notifications', 'rules'],
  removeRule: (ruleId: string) => ['notifications', 'remove-rule', ruleId],
} as const;
