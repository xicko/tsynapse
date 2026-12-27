const layout =
  '/^(all|(min|max)?-?(width|height)|top|right|bottom|left|start|end|inset.*|gap|lineHeight|letterSpacing|border.*Width|(flex|margin|padding|font|row|column).*)$/i';
const inMotion = '[key.name=/^(transitionDuration|animationDuration)$/]';

export const outsideOfJavaScript = [
  {
    selector:
      "ImportDeclaration[source.value='react-native'] > ImportSpecifier[imported.name=/^(Animated|LayoutAnimation|PanResponder)$/]",
    message:
      'Move with a CSS transition of Reanimated or with withTiming, and follow a finger with react-native-gesture-handler.',
  },
  {
    selector:
      'ImportDeclaration[source.value=/^react-native-(reanimated|worklets)$/] > ImportSpecifier[imported.name=/^(runOnJS|runOnUI)$/]',
    message: 'Use scheduleOnRN and scheduleOnUI of react-native-worklets.',
  },
];
export const underTheFinger = [
  {
    selector: 'Property[key.name=/^(disableReanimated|runOnJS)$/][value.value=true]',
    message:
      'This follows the finger through JavaScript. Keep the place in a shared value and tell React with scheduleOnRN.',
  },
];
export const withoutLayout = [
  {
    selector: `:matches(Property[key.name=/^(transitionProperty|animateOnly)$/], JSXAttribute[name.name='animateOnly']) Literal[value=${layout}]`,
    message:
      'Each frame would lay the page out again. Move transform or opacity, or use Reveal for a height.',
  },
  {
    selector:
      "JSXOpeningElement:has(> JSXAttribute[name.name='animation']):not(:has(> JSXAttribute[name.name='animateOnly']))",
    message: "Name what moves, for example animateOnly={['opacity']}.",
  },
];
export const lessMotion = [
  {
    selector: `Program:not(:has(ImportSpecifier[imported.name='useReducedMotion'])) :matches(Property${inMotion}, JSXAttribute[name.name='transition'])`,
    message: 'Ask useReducedMotion of Reanimated first, and take no time when it says so.',
  },
  {
    selector:
      "Property:matches([key.name='animated'][value.value=true], [key.name='animation'][value.type='Literal'][value.value!='none'])",
    message: 'Ask useReducedMotion of Reanimated first, and do not move when it says so.',
  },
];

export const movement = [outsideOfJavaScript, underTheFinger, withoutLayout, lessMotion];
