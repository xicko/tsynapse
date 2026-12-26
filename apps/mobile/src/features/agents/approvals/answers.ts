import type { AgentAnswer, AgentQuestion } from '@tsynapse/api';

export const wordsLimit = 4_000;

export type Given = {
  readonly choices: readonly number[];
  readonly usesWords: boolean;
  readonly words: string;
};

export const nothingGiven: Given = { choices: [], usesWords: false, words: '' };

export function isOneTap(questions: readonly AgentQuestion[]): boolean {
  const [only] = questions;
  return questions.length === 1 && only !== undefined && !only.multiple && only.choices.length > 0;
}

export function withChoice({ multiple }: AgentQuestion, given: Given, choice: number): Given {
  if (!multiple) return { ...given, choices: [choice], usesWords: false };
  const { choices } = given;
  return {
    ...given,
    choices: choices.includes(choice)
      ? choices.filter((other) => other !== choice)
      : [...choices, choice].sort((left, right) => left - right),
  };
}

export function withWords({ multiple }: AgentQuestion, given: Given): Given {
  if (multiple) return { ...given, usesWords: !given.usesWords };
  return { ...given, choices: [], usesWords: true };
}

export function answerTo(
  { choices: offered }: AgentQuestion,
  { choices, words, ...given }: Given,
  attachments: readonly string[] = [],
): AgentAnswer | undefined {
  const usesWords = given.usesWords || offered.length === 0;
  const text = usesWords ? words.trim() : '';
  const isOpen = text === '' && (usesWords || choices.length === 0);
  if (isOpen && attachments.length === 0) return undefined;
  return {
    ...(choices.length > 0 ? { choices: [...choices] } : {}),
    ...(text ? { text } : {}),
    ...(attachments.length > 0 ? { attachments: [...attachments] } : {}),
  };
}

export function answersTo(
  questions: readonly AgentQuestion[],
  given: readonly Given[],
  attachments: readonly (readonly string[])[],
): readonly AgentAnswer[] | undefined {
  const answers = questions.map((question, index) =>
    answerTo(question, given[index] ?? nothingGiven, attachments[index]),
  );
  const complete = answers.filter((answer) => answer !== undefined);
  return complete.length === questions.length ? complete : undefined;
}

export function inWords({ choices }: AgentQuestion, answer: AgentAnswer | undefined): string {
  const taken = (answer?.choices ?? []).flatMap((choice) => choices[choice]?.label ?? []);
  return [...taken, answer?.text ?? ''].filter(Boolean).join(', ');
}
