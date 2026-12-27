const { Component, createElement } = require('react');
const { View } = require('react-native');

const movement = 20;

class TrueSheet extends Component {
  componentDidMount() {
    this.props.onWillPresent?.({ nativeEvent: null });
  }

  async dismiss(animated = true) {
    if (animated) await new Promise((gone) => setTimeout(gone, movement));
    this.props.onDidDismiss?.({ nativeEvent: null });
  }

  render() {
    const { header, footer, children, ...sheet } = this.props;
    return createElement(View, sheet, header, children, footer);
  }
}

const TrueSheetOverlay = (props) => createElement(View, props);

module.exports = { TrueSheet, TrueSheetOverlay };
