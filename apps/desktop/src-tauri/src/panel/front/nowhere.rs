use super::Front;

pub enum Window {}

pub fn find() -> Option<Window> {
    None
}

impl Front for Window {
    fn holds_keys(&self) -> bool {
        match *self {}
    }

    fn bring_back(&self) {
        match *self {}
    }

    fn is_back(&self) -> bool {
        match *self {}
    }

    fn press_paste(&self) -> Result<(), String> {
        match *self {}
    }
}
