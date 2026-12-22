import { palette, type Hue, type Step } from './palette';

type Scale<Name extends string> = { [Key in Step as `${Name}${Key}`]: string };

const steps = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12] as const satisfies readonly Step[];

function mirrored(step: Step): Step {
  return (13 - step) as Step;
}

function scale<Name extends string>(name: Name, hue: Hue, inverted: boolean): Scale<Name> {
  return Object.fromEntries(
    steps.map((step) => [`${name}${step}`, palette[hue][inverted ? mirrored(step) : step]]),
  ) as Scale<Name>;
}

export function hueScales({ inverted }: { inverted: boolean }) {
  return {
    ...scale('gray', 'gray', inverted),
    ...scale('slate', 'slate', inverted),
    ...scale('brand', 'brand', inverted),
    ...scale('blue', 'blue', inverted),
    ...scale('indigo', 'indigo', inverted),
    ...scale('violet', 'violet', inverted),
    ...scale('pink', 'pink', inverted),
    ...scale('red', 'red', inverted),
    ...scale('orange', 'orange', inverted),
    ...scale('yellow', 'yellow', inverted),
    ...scale('green', 'green', inverted),
    ...scale('teal', 'teal', inverted),
    ...scale('cyan', 'cyan', inverted),
    ...scale('lime', 'lime', inverted),
  };
}

export function textScale({ inverted }: { inverted: boolean }) {
  return scale('color', 'gray', inverted);
}
