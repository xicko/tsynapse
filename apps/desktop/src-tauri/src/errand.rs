use std::{
    collections::HashMap,
    sync::{Mutex, MutexGuard, PoisonError},
};

use serde::{Deserialize, Serialize};
use tauri::ipc::Channel;

use crate::{error::Result, node::About, window, words::Language};

const MENU: &str = include_str!("../menu.json");

#[derive(Clone, Deserialize, Serialize)]
#[serde(untagged)]
pub enum Errand {
    Entry(String),
    Message(About),
}

#[derive(Deserialize)]
pub struct Entry {
    pub id: String,
    title: String,
    mn: String,
    pub key: Option<String>,
}

impl Entry {
    pub fn title(&self, language: Language) -> &str {
        match language {
            Language::English => &self.title,
            Language::Mongolian => &self.mn,
        }
    }
}

#[derive(Deserialize)]
pub struct Menu {
    pub settings: Entry,
    pub new: Vec<Entry>,
    pub view: Vec<Entry>,
    pub size: Vec<Entry>,
    pub back: Entry,
    pub pages: Vec<Entry>,
    pub help: Entry,
}

#[derive(Default)]
struct State {
    pages: HashMap<String, Channel<Errand>>,
    waiting: Option<Errand>,
}

impl State {
    fn tell(&self, window: &str, errand: Errand) -> bool {
        self.pages
            .get(window)
            .is_some_and(|page| page.send(errand).is_ok())
    }
}

pub struct Errands {
    pub menu: Menu,
    state: Mutex<State>,
}

impl Errands {
    pub fn load() -> Result<Self> {
        Ok(Self {
            menu: serde_json::from_str(MENU)?,
            state: Mutex::default(),
        })
    }

    pub fn knows(&self, id: &str) -> bool {
        let Menu {
            settings,
            new,
            view,
            size,
            back,
            pages,
            help,
        } = &self.menu;
        [settings, back, help]
            .into_iter()
            .chain(new)
            .chain(view)
            .chain(size)
            .chain(pages)
            .any(|entry| entry.id == id)
    }

    pub fn stays_in_window(&self, id: &str) -> bool {
        let Menu { size, back, .. } = &self.menu;
        back.id == id || size.iter().any(|entry| entry.id == id)
    }

    pub fn send_to(&self, window: &str, id: &str) -> bool {
        self.lock().tell(window, Errand::Entry(id.to_owned()))
    }

    pub fn send(&self, id: &str) {
        self.pass_on(Errand::Entry(id.to_owned()));
    }

    pub fn open(&self, about: About) {
        self.pass_on(Errand::Message(about));
    }

    fn pass_on(&self, errand: Errand) {
        let mut state = self.lock();
        let is_heard = state.tell(window::LABEL, errand.clone());
        state.waiting = (!is_heard).then_some(errand);
    }

    pub fn listen(&self, window: &str, page: Channel<Errand>) {
        let mut state = self.lock();
        if window == window::LABEL
            && let Some(errand) = state.waiting.take()
            && let Err(error) = page.send(errand)
        {
            log::error!("the page did not hear what to do: {error}");
        }
        state.pages.insert(window.to_owned(), page);
    }

    pub fn forget_page(&self, window: &str) {
        self.lock().pages.remove(window);
    }

    fn lock(&self) -> MutexGuard<'_, State> {
        self.state.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use tauri::ipc::InvokeResponseBody;

    use super::*;

    fn page() -> (Channel<Errand>, Arc<Mutex<Vec<String>>>) {
        let heard = Arc::<Mutex<Vec<String>>>::default();
        let kept = Arc::clone(&heard);
        let channel = Channel::new(move |body| {
            if let InvokeResponseBody::Json(errand) = body {
                kept.lock().unwrap().push(errand);
            }
            Ok(())
        });
        (channel, heard)
    }

    #[test]
    fn a_page_that_listens_hears_it_at_once() {
        let errands = Errands::load().unwrap();
        let (channel, heard) = page();
        errands.listen(window::LABEL, channel);
        errands.send("upload");
        errands.send("page devices");
        assert_eq!(*heard.lock().unwrap(), [r#""upload""#, r#""page devices""#]);
    }

    #[test]
    fn a_page_that_opens_later_hears_only_the_last_one_and_once() {
        let errands = Errands::load().unwrap();
        let (before, heard_before) = page();
        errands.listen(window::LABEL, before);
        errands.forget_page(window::LABEL);
        errands.send("upload");
        errands.send("start agent");
        let (after, heard_after) = page();
        errands.listen(window::LABEL, after);
        errands.forget_page(window::LABEL);
        let (last, heard_last) = page();
        errands.listen(window::LABEL, last);
        assert!(heard_before.lock().unwrap().is_empty());
        assert_eq!(*heard_after.lock().unwrap(), [r#""start agent""#]);
        assert!(heard_last.lock().unwrap().is_empty());
    }

    #[test]
    fn a_window_beside_the_main_one_hears_only_what_is_sent_to_it() {
        let errands = Errands::load().unwrap();
        let (beside, heard_beside) = page();
        errands.send("upload");
        errands.listen("session-1", beside);
        assert!(errands.send_to("session-1", "back"));
        errands.forget_page("session-1");
        assert!(!errands.send_to("session-1", "back"));
        let (main, heard) = page();
        errands.listen(window::LABEL, main);
        assert_eq!(*heard_beside.lock().unwrap(), [r#""back""#]);
        assert_eq!(*heard.lock().unwrap(), [r#""upload""#]);
    }

    #[test]
    fn the_way_back_and_the_size_belong_to_the_window_in_front() {
        let errands = Errands::load().unwrap();
        for id in ["back", "bigger", "smaller", "usual size"] {
            assert!(errands.stays_in_window(id), "{id}");
        }
        assert!(!errands.stays_in_window("search"));
    }

    #[test]
    fn a_click_on_a_message_waits_for_the_page() {
        let errands = Errands::load().unwrap();
        let line = r#"{"category":"note","noteId":"n1"}"#;
        errands.send("upload");
        errands.open(serde_json::from_str(line).unwrap());
        let (channel, heard) = page();
        errands.listen(window::LABEL, channel);
        assert_eq!(*heard.lock().unwrap(), [line]);
    }

    #[test]
    fn the_panel_names_an_entry_or_a_page() {
        for (told, is_entry) in [
            (r#""start agent""#, true),
            (r#"{"category":"agents","sessionId":"s1"}"#, false),
        ] {
            let errand = serde_json::from_str(told).unwrap();
            assert_eq!(matches!(errand, Errand::Entry(_)), is_entry, "{told}");
            assert_eq!(serde_json::to_string(&errand).unwrap(), told);
        }
        assert!(serde_json::from_str::<Errand>(r#"{"sessionId":"s1"}"#).is_err());
    }

    #[test]
    fn an_entry_has_its_name_in_the_chosen_language() {
        let back = Errands::load().unwrap().menu.back;
        assert_eq!(back.title(Language::English), "Back");
        assert_eq!(back.title(Language::Mongolian), "Буцах");
    }

    #[test]
    fn only_listed_errands_are_known() {
        let errands = Errands::load().unwrap();
        for id in [
            "page devices",
            "shortcuts",
            "page settings",
            "upload",
            "search",
            "new terminal",
            "bigger",
            "back",
        ] {
            assert!(errands.knows(id), "{id}");
        }
        assert!(!errands.knows("quit") && !errands.knows(""));
    }
}
