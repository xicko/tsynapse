import { Button, oneOff, useForFingers, useQuietSizes, type ButtonProps } from '@tsynapse/ui';

const low = oneOff(34, 'as high as an answer has to be for a mouse');
const lowerForAMouse = {
  height: low,
  minH: low,
} as const;
const round = oneOff(9, 'the corners of an answer');
const besideNothing = { px: '$3', mx: '$-3', self: 'flex-start', color: '$color' } as const;

export function AnswerButton(props: ButtonProps) {
  const isForFingers = useForFingers();
  const { answerLetters } = useQuietSizes();
  return (
    <Button
      px="$3.5"
      rounded={round}
      textProps={{ fontSize: answerLetters }}
      {...(isForFingers ? {} : lowerForAMouse)}
      {...(props.look === 'plain' ? besideNothing : {})}
      {...props}
    />
  );
}
