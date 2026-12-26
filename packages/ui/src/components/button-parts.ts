import { Button, styled } from 'tamagui';

import { oneOff } from '../theme/one-off';

export const pictureSize = oneOff(16, 'the usual height of an icon beside words of 15');
export const wordWeight = '500';

export const ButtonWords = styled(Button.Text, { fontWeight: wordWeight });
