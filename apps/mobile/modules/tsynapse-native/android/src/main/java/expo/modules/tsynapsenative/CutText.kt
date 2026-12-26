package expo.modules.tsynapsenative

private const val MOST_CHARACTERS_IN_AN_INTENT = 100_000

internal fun wasCut(text: CharSequence): Boolean = text.length >= MOST_CHARACTERS_IN_AN_INTENT - 1
