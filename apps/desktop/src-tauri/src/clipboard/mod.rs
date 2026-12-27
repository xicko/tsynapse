mod marks;
mod pictures;
mod system;
#[cfg(test)]
pub mod testing;

pub use system::{is_closed_to_apps, open};

use std::{
    hash::{DefaultHasher, Hash, Hasher},
    sync::{Arc, Mutex, MutexGuard, PoisonError, Weak},
    thread,
    time::{Duration, Instant, SystemTime},
};

use base64::prelude::{BASE64_STANDARD, Engine as _};
use serde::{Deserialize, Deserializer, de::Error as _};

use crate::words::Reason;

const LONGEST_TEXT: usize = 100 * 1024;
const LARGEST_PICTURE: usize = 10 * 1024 * 1024;
const SETTLING: Duration = Duration::from_millis(50);
const CLOCKS_DIFFER: Duration = Duration::from_secs(2);
const LOOK_AT_THE_TIME: Duration = Duration::from_secs(10);

type Refusal = Option<Reason>;

pub trait Watching: Send {}

pub trait Board: Send + Sync {
    fn refusal(&self) -> Refusal;
    fn formats(&self) -> Vec<String>;
    fn content(&self, format: &str) -> Option<Vec<u8>>;
    fn text(&self) -> Option<String>;
    fn picture(&self) -> Option<Vec<u8>>;
    fn put(&self, item: &Item, is_sensitive: bool) -> Result<(), String>;
    fn clear(&self) -> Result<(), String>;
    fn watch(&self, told: Box<dyn FnMut() + Send>) -> Result<Box<dyn Watching>, String>;
}

pub type Open = dyn Fn() -> Result<Arc<dyn Board>, Reason> + Send + Sync;

#[derive(Clone, PartialEq, Eq, Hash, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Item {
    Text(String),
    #[serde(deserialize_with = "from_base64")]
    Picture(Vec<u8>),
}

fn from_base64<'de, Source: Deserializer<'de>>(source: Source) -> Result<Vec<u8>, Source::Error> {
    BASE64_STANDARD
        .decode(String::deserialize(source)?)
        .map_err(Source::Error::custom)
}

pub enum Told {
    Copied(Item),
    Ignored,
    Refusal(Refusal),
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Clip {
    #[serde(flatten)]
    item: Item,
    seconds_old: u64,
    #[serde(default)]
    seconds_left: Option<u64>,
}

#[derive(Default)]
struct State {
    board: Option<Arc<dyn Board>>,
    refusal: Refusal,
    watching: Option<Box<dyn Watching>>,
    round: u64,
    changed_at: Option<SystemTime>,
    last_put: Option<u64>,
    puts: u64,
    holds_a_secret: bool,
    ignores_next: bool,
    takes_pictures: bool,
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

    pub fn start(&self, with_pictures: bool) -> Refusal {
        let mut state = self.lock();
        state.takes_pictures = with_pictures;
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
        if let Err(error) = self.write(&mut state, &clip.item, clip.seconds_left) {
            log::warn!("what another device copied did not reach the clipboard: {error}");
        }
    }

    pub fn take(&self, text: String, seconds_left: Option<u64>) -> Result<u64, String> {
        let mut state = self.lock();
        if state.board.is_none() {
            state.board = Some((self.open)().map_err(Reason::said)?);
        }
        self.write(&mut state, &Item::Text(text), seconds_left)?;
        state.changed_at = Some(SystemTime::now());
        Ok(state.puts)
    }

    pub fn still_has(&self, put: u64) -> bool {
        has(&self.lock(), put)
    }

    fn write(
        &self,
        state: &mut State,
        item: &Item,
        seconds_left: Option<u64>,
    ) -> Result<(), String> {
        let Some(board) = &state.board else {
            return Ok(());
        };
        board.put(item, seconds_left.is_some())?;
        state.puts += 1;
        state.holds_a_secret = seconds_left.is_some();
        state.last_put = Some(fingerprint(item));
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
        let found = read(&mut state);
        let (refusal, is_ignoring) = (state.refusal, state.ignores_next);
        drop(state);
        if refusal != before {
            (self.tell)(Told::Refusal(refusal));
        }
        if was_ignoring && !is_ignoring {
            (self.tell)(Told::Ignored);
        }
        let copied = match found {
            Some(Found::Item(item)) => Some(item),
            Some(Found::Picture(shown)) => self.read_picture(round, &shown),
            None => None,
        };
        if let Some(item) = copied {
            (self.tell)(Told::Copied(item));
        }
    }

    fn read_picture(&self, round: u64, shown: &Shown) -> Option<Item> {
        let picture = shown.board.picture()?;
        if picture.len() > LARGEST_PICTURE {
            log::info!("a copied picture stays here, it has more than 10 MB");
            return None;
        }
        let mut state = self.lock();
        let is_still_there = state.round == round && shown.board.formats() == shown.formats;
        let item = is_still_there.then_some(Item::Picture(picture));
        without_echo(&mut state, item)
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

struct Shown {
    board: Arc<dyn Board>,
    formats: Vec<String>,
}

enum Found {
    Item(Item),
    Picture(Shown),
}

fn read(state: &mut State) -> Option<Found> {
    let board = state.board.clone()?;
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
    let text = board.text();
    if board.formats() != formats {
        return None;
    }
    if text.is_none() && marks::name_a_text(&formats) {
        log::info!("nothing of a copy goes to other devices, because its text cannot be read");
        state.last_put = None;
        return None;
    }
    let text = text.filter(|text| !text.trim().is_empty());
    if text.is_none() && state.takes_pictures {
        return Some(Found::Picture(Shown { board, formats }));
    }
    let text = text.filter(|text| text.len() <= LONGEST_TEXT);
    without_echo(state, text.map(Item::Text)).map(Found::Item)
}

fn without_echo(state: &mut State, item: Option<Item>) -> Option<Item> {
    let last_put = state.last_put.take();
    if last_put.is_some() && last_put == item.as_ref().map(fingerprint) {
        state.last_put = last_put;
        return None;
    }
    item
}

fn fingerprint(item: &Item) -> u64 {
    let mut hasher = DefaultHasher::new();
    item.hash(&mut hasher);
    hasher.finish()
}

#[cfg(test)]
mod tests;
