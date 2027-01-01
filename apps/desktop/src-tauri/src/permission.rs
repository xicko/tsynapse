use std::{
    sync::{Mutex, MutexGuard, PoisonError},
    time::{Duration, Instant},
};

use tauri::{Manager, WebviewWindow, async_runtime::channel};
use tauri_plugin_dialog::{DialogExt, FilePath};

use crate::{
    desktop::{Desktop, LinkedHub},
    dialog::{self, Question},
    error::{Error, Result},
    settings::Settings,
    words::{Asks, words},
};

const QUIET_AFTER_A_NO: Duration = Duration::from_secs(30);

#[derive(Clone, Copy, Default)]
enum Last {
    #[default]
    Settled,
    Open,
    Refused(Instant),
}

#[derive(Default)]
pub struct Questions {
    last: Mutex<Last>,
}

pub struct OpenQuestion<'a> {
    questions: &'a Questions,
    refused_at: Option<Instant>,
}

impl Drop for OpenQuestion<'_> {
    fn drop(&mut self) {
        *self.questions.last() = self.refused_at.map_or(Last::Settled, Last::Refused);
    }
}

pub struct Agreement<'a> {
    hub: LinkedHub,
    _question: OpenQuestion<'a>,
}

impl Questions {
    fn begin(&self, now: Instant) -> Result<OpenQuestion<'_>> {
        let mut last = self.last();
        match *last {
            Last::Open => return Err(Error::AlreadyAsked),
            Last::Refused(at) => {
                let left = QUIET_AFTER_A_NO.saturating_sub(now.saturating_duration_since(at));
                if !left.is_zero() {
                    return Err(Error::JustRefused(left.as_secs().max(1)));
                }
            }
            Last::Settled => {}
        }
        *last = Last::Open;
        Ok(OpenQuestion {
            questions: self,
            refused_at: None,
        })
    }

    fn last(&self) -> MutexGuard<'_, Last> {
        self.last.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

pub async fn switch(
    window: &WebviewWindow,
    desktop: &Desktop,
    questions: &Questions,
    question: &Asks,
    on: bool,
    edit: impl FnOnce(&mut Settings) -> Result<()>,
) -> Result<()> {
    if !on {
        desktop.change(edit)?;
        return Ok(());
    }
    match agree(window, desktop.linked_hub()?, questions, question).await? {
        Some(agreement) => agreement.turn_on(desktop, edit),
        None => Ok(()),
    }
}

pub async fn agree<'a>(
    window: &WebviewWindow,
    hub: LinkedHub,
    questions: &'a Questions,
    question: &Asks,
) -> Result<Option<Agreement<'a>>> {
    let mut open = questions.begin(Instant::now())?;
    if ask(window, question, &hub.address).await {
        return Ok(Some(Agreement {
            hub,
            _question: open,
        }));
    }
    open.refused_at = Some(Instant::now());
    Ok(None)
}

impl Agreement<'_> {
    pub fn turn_on(
        self,
        desktop: &Desktop,
        switch: impl FnOnce(&mut Settings) -> Result<()>,
    ) -> Result<()> {
        desktop.change(|settings| turn_on_for(self.hub, settings, switch))?;
        Ok(())
    }
}

fn turn_on_for(
    hub: LinkedHub,
    settings: &mut Settings,
    switch: impl FnOnce(&mut Settings) -> Result<()>,
) -> Result<()> {
    if settings.hub.as_ref() != Some(&hub.address) {
        return Err(Error::AnotherHub);
    }
    settings.hub_device = Some(hub.device);
    switch(settings)
}

async fn ask(window: &WebviewWindow, question: &Asks, hub: &str) -> bool {
    let words = words();
    let question = Question {
        title: question.title,
        text: (question.text)(hub),
        no: words.keep_off,
        yes: words.allow,
    };
    dialog::agrees(window.app_handle(), Some(window), question).await
}

pub async fn choose_folder(
    window: &WebviewWindow,
    questions: &Questions,
    title: &str,
) -> Result<Option<String>> {
    let _question = questions.begin(Instant::now())?;
    pick_folder(window, title).await
}

pub async fn agree_on_folder<'a>(
    window: &WebviewWindow,
    desktop: &Desktop,
    questions: &'a Questions,
    title: &str,
) -> Result<Option<(Agreement<'a>, String)>> {
    let hub = desktop.linked_hub()?;
    let question = questions.begin(Instant::now())?;
    let folder = pick_folder(window, title).await?;
    Ok(folder.map(|folder| {
        let agreement = Agreement {
            hub,
            _question: question,
        };
        (agreement, folder)
    }))
}

async fn pick_folder(window: &WebviewWindow, title: &str) -> Result<Option<String>> {
    let (sender, mut answers) = channel(1);
    window
        .dialog()
        .file()
        .set_title(title)
        .set_parent(window)
        .pick_folder(move |folder| {
            let _ = sender.try_send(folder);
        });
    let folder = answers.recv().await.flatten();
    folder.map(|folder| folder_name(&folder)).transpose()
}

fn folder_name(folder: &FilePath) -> Result<String> {
    folder
        .as_path()
        .and_then(|path| path.to_str())
        .map(ToOwned::to_owned)
        .ok_or(Error::FolderName)
}

pub fn agent_folder(folder: String) -> Result<String> {
    if folder.contains(',') {
        return Err(Error::FolderName);
    }
    Ok(folder)
}

#[cfg(test)]
mod tests {
    use std::path::PathBuf;

    use super::*;
    use crate::words::Language;

    fn allow(settings: &mut Settings) -> Result<()> {
        settings.allowed.terminal = true;
        Ok(())
    }

    #[test]
    fn the_answer_counts_only_for_the_hub_in_the_question() {
        let hub = LinkedHub {
            address: "http://hub.test".into(),
            device: "nHUB1CNTRL".into(),
        };
        let mut settings = Settings {
            hub: Some("http://other.test".into()),
            ..Settings::default()
        };
        let refused = turn_on_for(hub.clone(), &mut settings, allow);
        assert!(matches!(refused, Err(Error::AnotherHub)));
        assert!(!settings.allowed.terminal);
        settings.hub = Some("http://hub.test".into());
        turn_on_for(hub, &mut settings, allow).unwrap();
        assert!(settings.allowed.terminal);
        assert_eq!(settings.hub_device.as_deref(), Some("nHUB1CNTRL"));
    }

    #[test]
    fn the_page_cannot_pile_up_questions() {
        let questions = Questions::default();
        let start = Instant::now();
        let mut open = questions.begin(start).unwrap();
        assert!(matches!(questions.begin(start), Err(Error::AlreadyAsked)));
        open.refused_at = Some(start);
        drop(open);
        let soon = start + Duration::from_secs(10);
        assert!(matches!(questions.begin(soon), Err(Error::JustRefused(20))));
        drop(questions.begin(start + QUIET_AFTER_A_NO).unwrap());
        questions.begin(start + QUIET_AFTER_A_NO).unwrap();
    }

    #[test]
    fn nothing_else_is_asked_until_an_agreement_took_effect() {
        let questions = Questions::default();
        let agreement = Agreement {
            hub: LinkedHub {
                address: "http://hub.test".into(),
                device: "nHUB1CNTRL".into(),
            },
            _question: questions.begin(Instant::now()).unwrap(),
        };
        assert!(matches!(
            questions.begin(Instant::now()),
            Err(Error::AlreadyAsked)
        ));
        drop(agreement);
        questions.begin(Instant::now()).unwrap();
    }

    #[test]
    fn the_question_says_what_it_allows() {
        let words = Language::English.words();
        for (question, power) in [
            (&words.wake, "wake"),
            (&words.adb, "install"),
            (&words.power, "shut it down"),
            (&words.terminal, "command"),
            (&words.agents, "command"),
            (&words.folders, "deleted"),
            (&words.mirror, "one-time codes"),
            (&words.paste, "terminal"),
            (&words.camera, "see live"),
        ] {
            assert!(
                (question.text)("http://hub.test").contains(power),
                "{power}"
            );
        }
    }

    #[test]
    fn a_folder_that_the_node_would_read_as_two_is_refused() {
        let name = |path: &str| folder_name(&FilePath::Path(PathBuf::from(path))).unwrap();
        let agents = |path: &str| agent_folder(name(path));
        assert_eq!(agents("/work/one two").unwrap(), "/work/one two");
        assert!(matches!(agents("/work/a,/"), Err(Error::FolderName)));
        assert_eq!(name("/work/a,/"), "/work/a,/");
    }
}
