import { Button, styled } from 'tamagui';

import { scale } from '../theme/scale';

export const pictureSize = scale.icon.standard;
export const wordWeight = '500';

export const ButtonWords = styled(Button.Text, { fontWeight: wordWeight });
