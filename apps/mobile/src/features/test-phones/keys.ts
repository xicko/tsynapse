export const testPhoneKeys = {
  list: ['test-phones', 'list'],
  allow: (deviceId: string) => ['test-phones', 'allow', deviceId],
  takeBack: (deviceId: string) => ['test-phones', 'take-back', deviceId],
  stopSimulated: (sessionId: string) => ['test-phones', 'stop-simulated', sessionId],
} as const;
