export const remoteKeys = {
  connections: ['adb', 'connections'],
  connect: (deviceId: string) => ['adb', 'connect', deviceId],
  commands: ['adb', 'commands'],
  deviceCommands: (deviceId: string) => ['adb', 'commands', deviceId],
  inputs: (deviceId: string) => ['adb', 'inputs', deviceId],
  unlock: (deviceId: string) => ['adb', 'unlock', deviceId],
} as const;
