const { Component, createElement } = require('react');
const { View } = require('react-native');

class TrueSheet extends Component {
  componentDidMount() {
    this.props.onWillPresent?.({ nativeEvent: null });
  }

  async dismiss() {
    this.props.onDidDismiss?.({ nativeEvent: null });
  }

  render() {
    const { header, footer, children, ...sheet } = this.props;
    return createElement(View, sheet, header, children, footer);
  }
}

const TrueSheetOverlay = (props) => createElement(View, props);

module.exports = { TrueSheet, TrueSheetOverlay };
