export const consentKeys = {
  all: ['consents'],
  waiting: ['consents', 'waiting'],
  one: (consentId: string) => ['consents', 'one', consentId],
  decide: (consentId: string) => ['consents', 'decide', consentId],
} as const;
