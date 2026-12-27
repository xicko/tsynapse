use std::error::Error;

use x11rb::{
    connection::Connection,
    errors::ReplyError,
    protocol::{
        xproto::{AtomEnum, ConnectionExt as _, KEY_PRESS_EVENT, KEY_RELEASE_EVENT},
        xtest::ConnectionExt as _,
    },
    rust_connection::RustConnection,
};

use super::Front;

const CONTROL: u32 = 0xffe3;
const LETTER_V: u32 = 0x76;
const NOW: u32 = 0;

type Answer<T> = Result<T, Box<dyn Error>>;

struct Screen {
    connection: RustConnection,
    root: u32,
    active_window: u32,
}

pub struct Window {
    screen: Screen,
    id: u32,
}

pub fn find() -> Option<Window> {
    let found = Screen::open().and_then(|screen| {
        let id = screen.window_in_front()?;
        Ok(id.map(|id| Window { screen, id }))
    });
    found.unwrap_or_else(|error| {
        log::warn!("nobody knows which window is in front: {error}");
        None
    })
}

impl Screen {
    fn open() -> Answer<Self> {
        let (connection, number) = x11rb::connect(None)?;
        let root = connection
            .setup()
            .roots
            .get(number)
            .ok_or("no screen")?
            .root;
        let active_window = connection
            .intern_atom(false, b"_NET_ACTIVE_WINDOW")?
            .reply()?
            .atom;
        Ok(Self {
            connection,
            root,
            active_window,
        })
    }

    fn window_in_front(&self) -> Result<Option<u32>, ReplyError> {
        let window = AtomEnum::WINDOW;
        let told = self
            .connection
            .get_property(false, self.root, self.active_window, window, 0, 1)?
            .reply()?;
        Ok(told
            .value32()
            .and_then(|mut ids| ids.next())
            .filter(|id| *id != x11rb::NONE))
    }

    fn has_a_key_down(&self) -> Result<bool, ReplyError> {
        let keys = self.connection.query_keymap()?.reply()?.keys;
        Ok(keys.iter().any(|eight| *eight != 0))
    }

    fn keys(&self, wanted: [u32; 2]) -> Answer<[u8; 2]> {
        let (first, last) = {
            let setup = self.connection.setup();
            (setup.min_keycode, setup.max_keycode)
        };
        let count = last.saturating_sub(first).saturating_add(1);
        let known = self
            .connection
            .get_keyboard_mapping(first, count)?
            .reply()?;
        let on_each_key = usize::from(known.keysyms_per_keycode.max(1));
        let mut found = [0; 2];
        for (key, symbol) in found.iter_mut().zip(wanted) {
            let mut each = (first..=last).zip(known.keysyms.chunks(on_each_key));
            *key = each
                .find(|(_, symbols)| symbols.contains(&symbol))
                .ok_or("this keyboard has no Ctrl+V")?
                .0;
        }
        Ok(found)
    }

    fn press_paste(&self) -> Answer<()> {
        let [control, letter] = self.keys([CONTROL, LETTER_V])?;
        for (kind, key) in [
            (KEY_PRESS_EVENT, control),
            (KEY_PRESS_EVENT, letter),
            (KEY_RELEASE_EVENT, letter),
            (KEY_RELEASE_EVENT, control),
        ] {
            self.connection
                .xtest_fake_input(kind, key, NOW, self.root, 0, 0, 0)?
                .check()?;
        }
        Ok(())
    }
}

impl Front for Window {
    fn holds_keys(&self) -> bool {
        self.screen.has_a_key_down().unwrap_or(true)
    }

    fn bring_back(&self) {}

    fn is_back(&self) -> bool {
        self.screen
            .window_in_front()
            .is_ok_and(|front| front == Some(self.id))
    }

    fn press_paste(&self) -> Result<(), String> {
        self.screen.press_paste().map_err(|error| error.to_string())
    }
}
