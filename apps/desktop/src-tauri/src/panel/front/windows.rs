use winsafe::{
    GetAsyncKeyState, HWND, HwKbMouse, KEYBDINPUT, MapVirtualKey, SendInput,
    co::{KEYEVENTF, MAPVK, VK},
};

use super::Front;

const HELD_WITH_A_CHOICE: [VK; 15] = [
    VK::RETURN,
    VK::CONTROL,
    VK::SHIFT,
    VK::MENU,
    VK::LWIN,
    VK::RWIN,
    VK::CHAR_1,
    VK::CHAR_2,
    VK::CHAR_3,
    VK::CHAR_4,
    VK::CHAR_5,
    VK::CHAR_6,
    VK::CHAR_7,
    VK::CHAR_8,
    VK::CHAR_9,
];

pub struct Window(HWND);

pub fn find() -> Option<Window> {
    HWND::GetForegroundWindow()
        .filter(HWND::IsWindowVisible)
        .map(Window)
}

impl Front for Window {
    fn holds_keys(&self) -> bool {
        HELD_WITH_A_CHOICE.into_iter().any(GetAsyncKeyState)
    }

    fn bring_back(&self) {
        self.0.SetForegroundWindow();
    }

    fn is_back(&self) -> bool {
        HWND::GetForegroundWindow().is_some_and(|front| front == self.0)
    }

    fn press_paste(&self) -> Result<(), String> {
        let keys = [
            pressed(VK::CONTROL),
            pressed(VK::CHAR_V),
            released(VK::CHAR_V),
            released(VK::CONTROL),
        ];
        match SendInput(&keys) {
            Ok(taken) if usize::try_from(taken) == Ok(keys.len()) => Ok(()),
            Ok(taken) => Err(format!("it took {taken} of {}", keys.len())),
            Err(error) => Err(error.to_string()),
        }
    }
}

fn pressed(key: VK) -> HwKbMouse {
    event(key, KEYEVENTF::default())
}

fn released(key: VK) -> HwKbMouse {
    event(key, KEYEVENTF::KEYUP)
}

fn event(key: VK, kind: KEYEVENTF) -> HwKbMouse {
    let place = MapVirtualKey(key.raw().into(), MAPVK::VK_TO_VSC);
    HwKbMouse::Kb(KEYBDINPUT {
        wVk: key,
        wScan: place.try_into().unwrap_or_default(),
        dwFlags: kind,
        ..KEYBDINPUT::default()
    })
}
