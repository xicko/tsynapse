export const notificationKeys = {
  lists: ['notifications', 'list'],
  list: (filter: object) => ['notifications', 'list', filter],
  details: ['notifications', 'detail'],
  detail: (notificationId: string) => ['notifications', 'detail', notificationId],
  answer: (notificationId: string) => ['notifications', 'answer', notificationId],
  putAway: ['notifications', 'put-away'],
  senders: ['notifications', 'senders'],
  rules: ['notifications', 'rules'],
  removeRule: ['notifications', 'remove-rule'],
  summaryApps: ['notifications', 'summary-apps'],
  chooseSummaryApp: ['notifications', 'choose-summary-app'],
} as const;
