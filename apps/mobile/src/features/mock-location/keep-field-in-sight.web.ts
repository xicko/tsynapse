export function keepFieldInSight(): void {
  const field = document.activeElement;
  if (field instanceof HTMLInputElement) field.scrollIntoView({ block: 'nearest' });
}
