# Clipboard

What is shared between the clipboards of the devices, where it is kept, and what never travels.

| Decision | Why |
| --- | --- |
| What is copied stays in the memory of the hub, for a day, and never in the database | The nightly backup would keep every copied text for weeks. A restart that empties the list costs little, because a clipboard is about the last minutes |
| Our own short list of rules finds secrets in a copied text (`secrecy`), not Betterleaks (`github.com/betterleaks/betterleaks` 2.0.3, MIT) | It looks for keys in source code and knows no one-time code and no password alone. It brings about 60 modules and 12 MB, and it does not run in Kotlin. The rules are one JSON file that a phone can read too |
| A text that looks like a secret is refused by the hub too, not only held on its device | The app in a browser and an older program do not know the rule. The refusal costs one more press and closes that gap |
