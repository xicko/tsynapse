export function firstLabel(deviceName: string): string {
  return deviceName.split('.')[0] || 'Unknown device';
}
