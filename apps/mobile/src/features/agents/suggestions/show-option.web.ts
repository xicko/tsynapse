export function showOption(id: string): void {
  document.getElementById(id)?.scrollIntoView({ block: 'nearest' });
}
