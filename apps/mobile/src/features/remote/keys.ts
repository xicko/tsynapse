export const remoteKeys = {
  connections: ['adb', 'connections'],
  cables: ['adb', 'cables'],
  connect: (deviceId: string) => ['adb', 'connect', deviceId],
  pair: (deviceId: string) => ['adb', 'pair', deviceId],
  pairingComputers: (deviceId: string) => ['adb', 'pairing-computers', deviceId],
  commands: ['adb', 'commands'],
  deviceCommands: (deviceId: string) => ['adb', 'commands', deviceId],
  inputs: (deviceId: string) => ['adb', 'inputs', deviceId],
  apps: (deviceId: string) => ['adb', 'apps', deviceId],
  appAction: (deviceId: string) => ['adb', 'app-action', deviceId],
  unlock: (deviceId: string) => ['adb', 'unlock', deviceId],
} as const;
