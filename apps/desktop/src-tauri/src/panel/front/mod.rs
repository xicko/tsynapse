#[cfg_attr(windows, path = "windows.rs")]
#[cfg_attr(target_os = "linux", path = "x11.rs")]
#[cfg_attr(target_os = "macos", path = "nowhere.rs")]
mod system;

use std::{
    thread,
    time::{Duration, Instant},
};

pub use system::{Window, find};

use crate::clipboard;

const PATIENCE: Patience = Patience {
    for_the_keys: Duration::from_secs(2),
    for_the_window: Duration::from_secs(1),
    settles: Duration::from_millis(60),
};
const LOOK_AGAIN: Duration = Duration::from_millis(10);

pub trait Front {
    fn holds_keys(&self) -> bool;
    fn bring_back(&self);
    fn is_back(&self) -> bool;
    fn press_paste(&self) -> Result<(), String>;
}

#[derive(Debug, PartialEq, Eq, thiserror::Error)]
pub enum Missed {
    #[error("a key was held for too long")]
    KeysHeld,
    #[error("another window came to the front")]
    AnotherWindow,
    #[error("something else was copied in between")]
    AnotherCopy,
    #[error("the system did not take the keys: {0}")]
    Refused(String),
}

#[derive(Clone, Copy)]
struct Patience {
    for_the_keys: Duration,
    for_the_window: Duration,
    settles: Duration,
}

pub fn takes_keys() -> bool {
    cfg!(not(target_os = "macos")) && !clipboard::is_closed_to_apps()
}

pub fn without_last_breaks(text: &str) -> String {
    text.trim_end_matches(['\r', '\n']).to_owned()
}

pub fn paste_into(
    front: &impl Front,
    is_still_copied: impl Fn() -> bool,
    leave: impl FnOnce(),
) -> Result<(), Missed> {
    paste_with(PATIENCE, front, is_still_copied, leave)
}

fn paste_with(
    patience: Patience,
    front: &impl Front,
    is_still_copied: impl Fn() -> bool,
    leave: impl FnOnce(),
) -> Result<(), Missed> {
    let are_released = comes_true(patience.for_the_keys, || !front.holds_keys());
    if are_released {
        front.bring_back();
    }
    leave();
    if !are_released {
        return Err(Missed::KeysHeld);
    }
    if !comes_true(patience.for_the_window, || front.is_back()) {
        return Err(Missed::AnotherWindow);
    }
    thread::sleep(patience.settles);
    if !is_still_copied() {
        return Err(Missed::AnotherCopy);
    }
    if !front.is_back() {
        return Err(Missed::AnotherWindow);
    }
    front.press_paste().map_err(Missed::Refused)
}

fn comes_true(patience: Duration, is_true: impl Fn() -> bool) -> bool {
    let since = Instant::now();
    loop {
        if is_true() {
            return true;
        }
        if since.elapsed() >= patience {
            return false;
        }
        thread::sleep(LOOK_AGAIN);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::{Cell, RefCell};

    use super::*;

    const QUICK: Patience = Patience {
        for_the_keys: Duration::from_millis(40),
        for_the_window: Duration::from_millis(40),
        settles: Duration::from_millis(1),
    };

    const UNHURRIED: Patience = Patience {
        for_the_keys: Duration::from_secs(20),
        for_the_window: Duration::from_secs(20),
        ..QUICK
    };

    struct Screen {
        looks_with_keys: Cell<u32>,
        looks_elsewhere: Cell<u32>,
        steps: RefCell<Vec<&'static str>>,
    }

    impl Screen {
        fn new(looks_with_keys: u32, looks_elsewhere: u32) -> Self {
            Self {
                looks_with_keys: Cell::new(looks_with_keys),
                looks_elsewhere: Cell::new(looks_elsewhere),
                steps: RefCell::default(),
            }
        }

        fn step(&self, step: &'static str) {
            self.steps.borrow_mut().push(step);
        }

        fn paste(
            &self,
            patience: Patience,
            is_still_copied: bool,
        ) -> (Result<(), Missed>, Vec<&'static str>) {
            let leave = || self.step("the panel leaves");
            let pasted = paste_with(patience, self, || is_still_copied, leave);
            (pasted, self.steps.take())
        }
    }

    fn is_left(looks: &Cell<u32>) -> bool {
        let left = looks.get();
        looks.set(left.saturating_sub(1));
        left > 0
    }

    impl Front for Screen {
        fn holds_keys(&self) -> bool {
            is_left(&self.looks_with_keys)
        }

        fn bring_back(&self) {
            self.step("back");
        }

        fn is_back(&self) -> bool {
            !is_left(&self.looks_elsewhere)
        }

        fn press_paste(&self) -> Result<(), String> {
            self.step("paste");
            Ok(())
        }
    }

    #[test]
    fn it_pastes_once_the_keys_are_up_and_the_window_is_back() {
        let (pasted, steps) = Screen::new(2, 2).paste(UNHURRIED, true);
        assert_eq!(pasted, Ok(()));
        assert_eq!(steps, ["back", "the panel leaves", "paste"]);
    }

    #[test]
    fn a_key_that_stays_down_never_reaches_the_program_with_a_paste() {
        let (pasted, steps) = Screen::new(u32::MAX, 0).paste(QUICK, true);
        assert_eq!(pasted, Err(Missed::KeysHeld));
        assert_eq!(steps, ["the panel leaves"]);
    }

    #[test]
    fn nothing_is_pasted_into_another_window() {
        let (pasted, steps) = Screen::new(0, u32::MAX).paste(QUICK, true);
        assert_eq!(pasted, Err(Missed::AnotherWindow));
        assert_eq!(steps, ["back", "the panel leaves"]);
    }

    #[test]
    fn a_command_does_not_run_by_the_line_break_at_its_end() {
        assert_eq!(without_last_breaks("  one\r\ntwo\r\n\n"), "  one\r\ntwo");
    }

    #[test]
    fn what_was_copied_in_between_is_not_pasted() {
        let (pasted, steps) = Screen::new(0, 0).paste(UNHURRIED, false);
        assert_eq!(pasted, Err(Missed::AnotherCopy));
        assert_eq!(steps, ["back", "the panel leaves"]);
    }
}
