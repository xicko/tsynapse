use std::{error::Error, fs, io};

use x11rb::{
    connection::Connection,
    errors::ReplyError,
    protocol::{
        res::{ClientIdMask, ClientIdSpec, ConnectionExt as _},
        xproto::{
            AtomEnum, ConnectionExt as _, GrabMode, GrabStatus, KEY_PRESS_EVENT, KEY_RELEASE_EVENT,
        },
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
        let Some(id) = screen.window_in_front()? else {
            return Ok(None);
        };
        let takes_paste = !runs_a_terminal(screen.process_of(id)?)?;
        Ok(takes_paste.then_some(Window { screen, id }))
    });
    found.unwrap_or_else(|error| {
        log::warn!("the panel only copies, the program in front is unknown: {error}");
        None
    })
}

fn runs_a_terminal(process: u32) -> io::Result<bool> {
    for file in fs::read_dir(format!("/proc/{process}/fd"))? {
        match fs::read_link(file?.path()) {
            Ok(path) if path.file_name().is_some_and(|name| name == "ptmx") => return Ok(true),
            Err(error) if error.kind() != io::ErrorKind::NotFound => return Err(error),
            Ok(_) | Err(_) => {}
        }
    }
    Ok(false)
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

    fn process_of(&self, window: u32) -> Answer<u32> {
        let asked = ClientIdSpec {
            client: window,
            mask: ClientIdMask::LOCAL_CLIENT_PID,
        };
        let told = self.connection.res_query_client_ids(&[asked])?.reply()?;
        let process = told.ids.iter().find_map(|id| id.value.first());
        Ok(*process.ok_or("it runs on another computer")?)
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

    fn is_keyboard_taken(&self) -> Answer<bool> {
        let mode = GrabMode::ASYNC;
        let asked = self
            .connection
            .grab_keyboard(false, self.root, NOW, mode, mode)?;
        if asked.reply()?.status != GrabStatus::SUCCESS {
            return Ok(true);
        }
        self.connection.ungrab_keyboard(NOW)?.check()?;
        Ok(false)
    }

    fn press_paste(&self, window: u32) -> Answer<()> {
        let keys = self.keys([CONTROL, LETTER_V])?;
        self.connection.grab_server()?.check()?;
        let pressed = self.press_while_others_wait(window, keys);
        let let_go = self.connection.ungrab_server()?.check();
        pressed?;
        Ok(let_go?)
    }

    fn press_while_others_wait(&self, window: u32, [control, letter]: [u8; 2]) -> Answer<()> {
        if self.window_in_front()? != Some(window) {
            return Err("another window came to the front".into());
        }
        if self.is_keyboard_taken()? {
            return Err("another program holds the keyboard, as a lock screen does".into());
        }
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
        let pressed = self.screen.press_paste(self.id);
        pressed.map_err(|error| error.to_string())
    }
}

#[cfg(test)]
mod tests {
    use std::{
        fs::File,
        process::{self, Command},
    };

    use super::*;

    #[test]
    fn a_program_that_runs_a_terminal_is_known_by_what_it_holds() {
        let mut quiet = Command::new("sleep").arg("60").spawn().unwrap();
        assert!(!runs_a_terminal(quiet.id()).unwrap());
        quiet.kill().unwrap();
        quiet.wait().unwrap();
        let _terminal = File::open("/dev/ptmx").unwrap();
        assert!(runs_a_terminal(process::id()).unwrap());
    }
}
