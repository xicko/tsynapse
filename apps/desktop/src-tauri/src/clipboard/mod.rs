mod marks;
mod system;
#[cfg(test)]
pub mod testing;

pub use system::{is_closed_to_apps, open};

use std::{
    sync::{Arc, Mutex, MutexGuard, PoisonError, Weak},
    thread,
    time::{Duration, Instant, SystemTime},
};

use serde::Deserialize;

const LONGEST_TEXT: usize = 100 * 1024;
const SETTLING: Duration = Duration::from_millis(50);
const CLOCKS_DIFFER: Duration = Duration::from_secs(2);
const LOOK_AT_THE_TIME: Duration = Duration::from_secs(10);

type Refusal = Option<&'static str>;

pub trait Watching: Send {}

pub trait Board: Send {
    fn refusal(&self) -> Refusal;
    fn formats(&self) -> Vec<String>;
    fn content(&self, format: &str) -> Option<Vec<u8>>;
    fn text(&self) -> Option<String>;
    fn put(&self, text: &str, is_sensitive: bool) -> Result<(), String>;
    fn clear(&self) -> Result<(), String>;
    fn watch(&self, told: Box<dyn FnMut() + Send>) -> Result<Box<dyn Watching>, String>;
}

pub type Open = dyn Fn() -> Result<Box<dyn Board>, &'static str> + Send + Sync;

pub enum Told {
    Copied(String),
    Ignored,
    Refusal(Refusal),
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Clip {
    text: String,
    seconds_old: u64,
    #[serde(default)]
    seconds_left: Option<u64>,
}

#[derive(Default)]
struct State {
    board: Option<Box<dyn Board>>,
    refusal: Refusal,
    watching: Option<Box<dyn Watching>>,
    round: u64,
    changed_at: Option<SystemTime>,
    last_put: Option<String>,
    puts: u64,
    holds_a_secret: bool,
    ignores_next: bool,
}

pub struct Clipboard {
    this: Weak<Self>,
    open: Box<Open>,
    tell: Box<dyn Fn(Told) + Send + Sync>,
    state: Mutex<State>,
}

impl Clipboard {
    pub fn new(open: Box<Open>, tell: impl Fn(Told) + Send + Sync + 'static) -> Arc<Self> {
        Arc::new_cyclic(|this| Self {
            this: this.clone(),
            open,
            tell: Box::new(tell),
            state: Mutex::default(),
        })
    }

    pub fn start(&self) -> Refusal {
        let mut state = self.lock();
        if state.board.is_none() {
            match (self.open)() {
                Ok(board) => state.board = Some(board),
                Err(refusal) => return Some(refusal),
            }
        }
        let State {
            board: Some(board), ..
        } = &*state
        else {
            return None;
        };
        let refusal = board.refusal();
        if state.watching.is_some() {
            state.refusal = refusal;
            return refusal;
        }
        let (owner, round) = (self.this.clone(), state.round + 1);
        let told = move || {
            if let Some(clipboard) = owner.upgrade() {
                clipboard.look(round);
            }
        };
        match board.watch(Box::new(told)) {
            Ok(watching) => {
                state.round = round;
                state.watching = Some(watching);
            }
            Err(error) => log::warn!("nobody watches the clipboard: {error}"),
        }
        state.refusal = refusal;
        refusal
    }

    pub fn stop(&self) {
        let mut state = self.lock();
        state.round += 1;
        state.watching = None;
        state.changed_at = None;
        state.last_put = None;
        state.ignores_next = false;
    }

    pub fn ignore_next(&self, on: bool) {
        self.lock().ignores_next = on;
    }

    pub fn put(&self, clip: Clip) {
        let mut state = self.lock();
        let is_older = state
            .changed_at
            .and_then(|changed| changed.elapsed().ok())
            .is_some_and(|since| Duration::from_secs(clip.seconds_old) > since + CLOCKS_DIFFER);
        if is_older || state.watching.is_none() {
            return;
        }
        if let Err(error) = self.write(&mut state, clip.text, clip.seconds_left) {
            log::warn!("a text of another device did not reach the clipboard: {error}");
        }
    }

    pub fn take(&self, text: String, seconds_left: Option<u64>) -> Result<u64, String> {
        let mut state = self.lock();
        if state.board.is_none() {
            state.board = Some((self.open)()?);
        }
        self.write(&mut state, text, seconds_left)?;
        state.changed_at = Some(SystemTime::now());
        Ok(state.puts)
    }

    pub fn still_has(&self, put: u64) -> bool {
        has(&self.lock(), put)
    }

    fn write(
        &self,
        state: &mut State,
        text: String,
        seconds_left: Option<u64>,
    ) -> Result<(), String> {
        let Some(board) = &state.board else {
            return Ok(());
        };
        board.put(&text, seconds_left.is_some())?;
        state.puts += 1;
        state.holds_a_secret = seconds_left.is_some();
        state.last_put = Some(text);
        if let Some(seconds) = seconds_left {
            self.clear_after(Duration::from_secs(seconds), state.puts);
        }
        Ok(())
    }

    fn clear_after(&self, time: Duration, put: u64) {
        let owner = self.this.clone();
        thread::spawn(move || {
            wait_also_asleep(time);
            if let Some(clipboard) = owner.upgrade() {
                clipboard.clear(put);
            }
        });
    }

    pub fn leave_no_secret(&self) {
        let state = self.lock();
        let secret = state.holds_a_secret.then_some(state.puts);
        drop(state);
        if let Some(put) = secret {
            self.clear(put);
        }
    }

    fn clear(&self, put: u64) {
        let mut state = self.lock();
        let Some(board) = &state.board else { return };
        if has(&state, put) {
            if let Err(error) = board.clear() {
                log::warn!("a secret was not taken off the clipboard: {error}");
            }
            state.last_put = None;
            state.holds_a_secret = false;
        }
    }

    fn look(&self, round: u64) {
        thread::sleep(SETTLING);
        let mut state = self.lock();
        if state.round != round || state.watching.is_none() {
            return;
        }
        let (before, was_ignoring) = (state.refusal, state.ignores_next);
        let copied = read(&mut state);
        let (refusal, is_ignoring) = (state.refusal, state.ignores_next);
        drop(state);
        if refusal != before {
            (self.tell)(Told::Refusal(refusal));
        }
        if was_ignoring && !is_ignoring {
            (self.tell)(Told::Ignored);
        }
        if let Some(text) = copied {
            (self.tell)(Told::Copied(text));
        }
    }

    fn lock(&self) -> MutexGuard<'_, State> {
        self.state.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

fn has(state: &State, put: u64) -> bool {
    let is_ours = |board: &dyn Board| board.formats().iter().any(|format| format == marks::OURS);
    state.puts == put && state.board.as_deref().is_some_and(is_ours)
}

fn wait_also_asleep(time: Duration) {
    let (awake, clock) = (Instant::now(), SystemTime::now());
    loop {
        let gone = clock.elapsed().unwrap_or_default().max(awake.elapsed());
        let left = time.saturating_sub(gone);
        if left.is_zero() {
            return;
        }
        thread::sleep(left.min(LOOK_AT_THE_TIME));
    }
}

fn read(state: &mut State) -> Option<String> {
    let board = state.board.as_ref()?;
    let formats = board.formats();
    if formats.iter().any(|format| format == marks::OURS) {
        return None;
    }
    state.changed_at = Some(SystemTime::now());
    if std::mem::take(&mut state.ignores_next) {
        state.last_put = None;
        return None;
    }
    state.refusal = board.refusal();
    if state.refusal.is_some() || !marks::may_travel(&formats, |format| board.content(format)) {
        return None;
    }
    let text = board.text()?;
    if board.formats() != formats {
        return None;
    }
    let is_an_echo = state.last_put.as_ref() == Some(&text);
    if !is_an_echo {
        state.last_put = None;
    }
    (!is_an_echo && !text.trim().is_empty() && text.len() <= LONGEST_TEXT).then_some(text)
}

#[cfg(test)]
mod tests;
