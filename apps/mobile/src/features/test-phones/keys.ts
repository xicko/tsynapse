export const testPhoneKeys = {
  list: ['test-phones', 'list'],
  allow: (deviceId: string) => ['test-phones', 'allow', deviceId],
  takeBack: (deviceId: string) => ['test-phones', 'take-back', deviceId],
} as const;
