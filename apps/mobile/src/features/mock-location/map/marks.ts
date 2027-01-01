export function numberedMark(label: string): HTMLButtonElement {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'tsyn-point';
  button.setAttribute('aria-label', label);
  const face = document.createElement('span');
  button.append(face);
  return button;
}

type PhoneMark = {
  readonly element: HTMLElement;
  readonly turn: (bearing: number | undefined) => void;
};

export function phoneMark(label: string): PhoneMark {
  const element = document.createElement('div');
  element.className = 'tsyn-phone';
  element.setAttribute('role', 'img');
  element.setAttribute('aria-label', label);
  const arrow = document.createElement('i');
  const dot = document.createElement('b');
  element.append(arrow, dot);
  return {
    element,
    turn: (bearing) => {
      element.dataset.goes = String(bearing !== undefined);
      if (bearing !== undefined) arrow.style.transform = `rotate(${bearing}deg)`;
    },
  };
}
