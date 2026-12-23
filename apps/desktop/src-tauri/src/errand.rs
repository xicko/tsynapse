use std::sync::{Mutex, MutexGuard, PoisonError};

use serde::Deserialize;
use tauri::ipc::Channel;

use crate::error::Result;

const MENU: &str = include_str!("../menu.json");

#[derive(Deserialize)]
pub struct Errand {
    pub id: String,
    pub title: String,
    pub key: Option<String>,
}

#[derive(Deserialize)]
pub struct Menu {
    pub settings: Errand,
    pub new: Vec<Errand>,
    pub view: Vec<Errand>,
    pub pages: Vec<Errand>,
    pub help: Errand,
}

#[derive(Default)]
struct State {
    page: Option<Channel<String>>,
    waiting: Option<String>,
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
            pages,
            help,
        } = &self.menu;
        [settings, help]
            .into_iter()
            .chain(new)
            .chain(view)
            .chain(pages)
            .any(|errand| errand.id == id)
    }

    pub fn send(&self, id: &str) {
        let mut state = self.lock();
        let is_heard = state
            .page
            .as_ref()
            .is_some_and(|page| page.send(id.to_owned()).is_ok());
        state.waiting = (!is_heard).then(|| id.to_owned());
    }

    pub fn listen(&self, page: Channel<String>) {
        let mut state = self.lock();
        if let Some(id) = state.waiting.take()
            && let Err(error) = page.send(id)
        {
            log::error!("the page did not hear what to do: {error}");
        }
        state.page = Some(page);
    }

    pub fn forget_page(&self) {
        self.lock().page = None;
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

    fn page() -> (Channel<String>, Arc<Mutex<Vec<String>>>) {
        let heard = Arc::<Mutex<Vec<String>>>::default();
        let kept = Arc::clone(&heard);
        let channel = Channel::new(move |body| {
            if let InvokeResponseBody::Json(id) = body {
                kept.lock().unwrap().push(id);
            }
            Ok(())
        });
        (channel, heard)
    }

    #[test]
    fn a_page_that_listens_hears_it_at_once() {
        let errands = Errands::load().unwrap();
        let (channel, heard) = page();
        errands.listen(channel);
        errands.send("upload");
        errands.send("page devices");
        assert_eq!(*heard.lock().unwrap(), [r#""upload""#, r#""page devices""#]);
    }

    #[test]
    fn a_page_that_opens_later_hears_only_the_last_one_and_once() {
        let errands = Errands::load().unwrap();
        let (before, heard_before) = page();
        errands.listen(before);
        errands.forget_page();
        errands.send("upload");
        errands.send("start agent");
        let (after, heard_after) = page();
        errands.listen(after);
        errands.forget_page();
        let (last, heard_last) = page();
        errands.listen(last);
        assert!(heard_before.lock().unwrap().is_empty());
        assert_eq!(*heard_after.lock().unwrap(), [r#""start agent""#]);
        assert!(heard_last.lock().unwrap().is_empty());
    }

    #[test]
    fn only_listed_errands_are_known() {
        let errands = Errands::load().unwrap();
        for id in [
            "page nodes",
            "shortcuts",
            "page settings",
            "upload",
            "search",
        ] {
            assert!(errands.knows(id), "{id}");
        }
        assert!(!errands.knows("quit") && !errands.knows(""));
    }
}
