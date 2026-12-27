import { doing } from './draw-in-browser';

const pressable = 'button, [role=button], [role=tab]';

export const pageText = (): string => document.body.textContent;

export const findNamed = (name: string | RegExp): HTMLElement | undefined =>
  [...document.querySelectorAll<HTMLElement>(pressable)].find((found) => {
    const label = found.getAttribute('aria-label') ?? found.textContent;
    return typeof name === 'string' ? label === name : name.test(label);
  });

export const pressNamed = (name: string | RegExp): Promise<void> =>
  doing(() => {
    const found = findNamed(name);
    if (!found) throw new Error(`Nothing is called ${name}: ${pageText()}`);
    found.click();
  });
