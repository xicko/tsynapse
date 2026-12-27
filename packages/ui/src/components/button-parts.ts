import { Button, styled } from 'tamagui';

import { appFont } from '../theme/font';
import { scale } from '../theme/scale';

export const pictureSize = scale.icon.standard;
export const pictureScale = pictureSize / appFont.size.true;
export const wordWeight = '500';

export const ButtonWords = styled(Button.Text, { fontWeight: wordWeight });
