use base64::prelude::{BASE64_STANDARD, Engine as _};

use super::{Desktop, tell};
use crate::{
    clipboard::{Item, Told},
    error::{Error, Result},
    node::{Copying, Message},
    settings::Settings,
    words::{Note, words},
};

impl Desktop {
    pub(super) fn heard_from_the_clipboard(&self, told: Told) {
        match told {
            Told::Copied(Item::Text(text)) => self.say_copying(&Copying::Copied(&text)),
            Told::Copied(Item::Picture(picture)) => {
                self.say_copying(&Copying::Picture(BASE64_STANDARD.encode(picture)));
            }
            Told::Ignored => self.show(|view| view.ignores_next_copy = false),
            Told::Refusal(problem) => self.show(|view| view.clipboard_problem = problem),
        }
    }

    pub(super) fn share_the_clipboard(&self, with_pictures: bool) {
        let problem = self.clipboard.start(with_pictures);
        self.show(|view| view.clipboard_problem = problem);
        if problem.is_some() {
            return;
        }
        let words = words();
        self.say_once(
            |settings| &mut settings.clipboard_told_for,
            "clipboard",
            &words.shares_texts,
        );
        if with_pictures {
            self.say_once(
                |settings| &mut settings.pictures_told_for,
                "clipboard-pictures",
                &words.shares_pictures,
            );
        }
    }

    fn say_once(
        &self,
        told_for: fn(&mut Settings) -> &mut Option<String>,
        name: &str,
        note: &Note,
    ) {
        let mut settings = self.settings();
        let hub = settings.hub.clone();
        if *told_for(&mut settings) == hub {
            return;
        }
        let noted = self.change(|settings| {
            *told_for(settings) = hub;
            Ok(())
        });
        if let Err(error) = noted {
            log::warn!("the note about the clipboard will come again: {error}");
        }
        (self.show_message)(Message {
            name: Some(name.into()),
            title: note.title.into(),
            body: note.body.into(),
            about: None,
            code: None,
        });
    }

    pub(super) fn leave_the_clipboard(&self) {
        self.clipboard.stop();
        let mut state = self.lock();
        let kept = state.view.kept.take();
        let problem = state.view.clipboard_problem.take();
        let ignored = std::mem::take(&mut state.view.ignores_next_copy);
        if kept.is_some() || problem.is_some() || ignored {
            tell(&state);
        }
    }

    pub fn take(&self, item: &Item, seconds_left: Option<u64>) -> Result<u64> {
        self.clipboard
            .take(item, seconds_left)
            .map_err(Error::Clipboard)
    }

    pub fn still_has(&self, put: u64) -> bool {
        self.clipboard.still_has(put)
    }

    pub fn ignore_next_copy(&self, on: bool) {
        self.clipboard.ignore_next(on);
        self.show(|view| view.ignores_next_copy = on);
    }
}
