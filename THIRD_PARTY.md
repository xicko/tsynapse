# Work of others

tsynapse is under the [MIT license](LICENSE). These parts of the repository belong to others and keep their own terms.

| What | Where | Terms |
| --- | --- | --- |
| [Inter](https://github.com/rsms/inter) 4.1, a typeface | `packages/ui/assets/fonts`, cut smaller for browsers in `web` | [SIL Open Font License 1.1](packages/ui/assets/fonts/LICENSE) |
| Six small icons of the Android app after [Lucide](https://github.com/lucide-icons/lucide): a computer, a phone, a plug, a flash, power and refresh | `apps/mobile/modules/tsynapse-native/android/src/main/res` | [ISC license](scripts/licenses/lucide.txt) |
| The server part of [scrcpy](https://github.com/Genymobile/scrcpy) 5.2, unchanged | `server/internal/node/screen/scrcpy` | [Apache License 2.0](server/internal/node/screen/scrcpy/LICENSE) |
| The snapshot helper of [agent-device](https://github.com/callstack/agent-device) 0.22.14, unchanged | `server/internal/node/adb/look/helper` | [MIT license](server/internal/node/adb/look/helper/LICENSE) |

`tsyn licenses` prints the licenses of scrcpy and of the helper, because every `tsyn` contains them.

## Logos

`packages/ui/assets/images` has the logos of Android, Apple, Linux and Windows. The apps show them only to say which system a device runs. They are trademarks of their owners and not under the MIT license. None of these owners has anything to do with tsynapse.

- The Android robot is reproduced or modified from work created and shared by Google and used according to terms described in the [Creative Commons 3.0 Attribution License](https://creativecommons.org/licenses/by/3.0/).
- Tux, the penguin of Linux, was drawn by Larry Ewing with The GIMP.

## Libraries

The libraries that a build downloads are listed in `server/go.mod`, `pnpm-lock.yaml` and `apps/desktop/src-tauri/Cargo.lock`. They are under MIT, BSD, ISC, Apache 2.0 and similar terms, and a few under MPL 2.0.

A finished program contains such libraries, so it brings their licenses along. The app shows its own and those of the hub under **Settings > About > Licenses**. They are also here:

- `tsyn licenses` prints those of `tsyn`.
- The web app has them in `licenses.txt`, next to its first page.
- The desktop app has a file `licenses.txt` too, with its Rust libraries: in `Contents/Resources` on a Mac, in `/usr/lib/tsynapse` on Linux and beside the program on Windows.
- The Android app has it as `assets/licenses.txt` in the APK, with its Android libraries and what is built into them: the C++ libraries inside React Native, those that decode pictures, and what the libraries of Google list themselves.
- The iPhone app has it as `licenses.txt` in the app, with its pods and the same C++ libraries.

The AppImage also takes system libraries such as GTK along. `linuxdeploy`, which packs it, puts the notice of each into `usr/share/doc` inside the AppImage, and `licenses.txt` has the standard texts to which these notices point. `tsynapse-linux-amd64.appimage --appimage-extract` unpacks both.
