use std::{
    sync::{Mutex, MutexGuard, PoisonError},
    time::{Duration, Instant},
};

use tauri::{WebviewWindow, async_runtime::channel};
use tauri_plugin_dialog::{
    DialogExt, FilePath, MessageDialogButtons, MessageDialogKind, MessageDialogResult,
};

use crate::{
    desktop::{Desktop, LinkedHub},
    error::{Error, Result},
    settings::Settings,
};

const ALLOW: &str = "Allow";
const QUIET_AFTER_A_NO: Duration = Duration::from_secs(30);

pub struct Question {
    title: &'static str,
    text: String,
}

pub fn about_power(hub: &str) -> Question {
    Question {
        title: "Let your devices turn this computer off?",
        text: format!(
            "Everyone who can use the hub at {hub} will be able to put this computer to sleep, \
             shut it down, restart it or lock it from any of their devices, also while you work \
             here."
        ),
    }
}

pub fn about_terminal(hub: &str) -> Question {
    Question {
        title: "Allow a shell on this computer?",
        text: format!(
            "Everyone who can use the hub at {hub} will be able to open a shell on this computer \
             and run any command as you, from any of their devices, also while nobody sits here."
        ),
    }
}

pub fn about_agents(hub: &str) -> Question {
    Question {
        title: "Allow agents on this computer?",
        text: format!(
            "Everyone who can use the hub at {hub} will be able to start coding agents on this \
             computer. An agent works as you in the folders that you chose: it can read and \
             change their files and run commands."
        ),
    }
}

pub fn about_folders(hub: &str) -> Question {
    Question {
        title: "Keep folders of this computer equal?",
        text: format!(
            "Everyone who can use the hub at {hub} will be able to choose a folder in your home \
             folder. Its files go to the other computers that hold it, and what changes or is \
             deleted there changes here, too."
        ),
    }
}

pub fn about_mirror(hub: &str) -> Question {
    Question {
        title: "Send the notifications of this computer?",
        text: format!(
            "Everyone who can use the hub at {hub} will be able to read the notifications of \
             this computer on any of their devices, with their full text. That includes private \
             messages and one-time codes."
        ),
    }
}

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

pub async fn grant(
    window: &WebviewWindow,
    desktop: &Desktop,
    questions: &Questions,
    question: impl FnOnce(&str) -> Question,
    switch: impl FnOnce(&mut Settings) -> Result<()>,
) -> Result<()> {
    match agree(window, desktop, questions, question).await? {
        Some(agreement) => agreement.turn_on(desktop, switch),
        None => Ok(()),
    }
}

pub async fn agree<'a>(
    window: &WebviewWindow,
    desktop: &Desktop,
    questions: &'a Questions,
    question: impl FnOnce(&str) -> Question,
) -> Result<Option<Agreement<'a>>> {
    let hub = desktop.linked_hub()?;
    let mut open = questions.begin(Instant::now())?;
    if ask(window, question(&hub.address)).await {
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

async fn ask(window: &WebviewWindow, question: Question) -> bool {
    let (sender, mut answers) = channel(1);
    window
        .dialog()
        .message(question.text)
        .title(question.title)
        .kind(MessageDialogKind::Warning)
        .buttons(buttons())
        .parent(window)
        .show_with_result(move |answer| {
            let _ = sender.try_send(allows(&answer));
        });
    answers.recv().await.unwrap_or_default()
}

fn buttons() -> MessageDialogButtons {
    MessageDialogButtons::YesNoCancelCustom("Keep it off".into(), ALLOW.into(), "Cancel".into())
}

fn allows(answer: &MessageDialogResult) -> bool {
    matches!(answer, MessageDialogResult::Custom(label) if label == ALLOW)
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

    fn allow(settings: &mut Settings) -> Result<()> {
        settings.terminal = true;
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
        assert!(!settings.terminal);
        settings.hub = Some("http://hub.test".into());
        turn_on_for(hub, &mut settings, allow).unwrap();
        assert!(settings.terminal);
        assert_eq!(settings.hub_device.as_deref(), Some("nHUB1CNTRL"));
    }

    #[test]
    fn a_key_that_was_meant_for_something_else_never_allows() {
        let MessageDialogButtons::YesNoCancelCustom(return_key, allow, space_key) = buttons()
        else {
            unreachable!();
        };
        let answer = |label: String| allows(&MessageDialogResult::Custom(label));
        assert!(answer(allow));
        assert!(!answer(return_key), "the first button is the default one");
        assert!(!answer(space_key), "macOS puts the focus on the last one");
        for closed in [
            MessageDialogResult::Cancel,
            MessageDialogResult::No,
            MessageDialogResult::Ok,
            MessageDialogResult::Yes,
        ] {
            assert!(!allows(&closed));
        }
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
    fn the_question_names_the_hub_and_what_it_allows() {
        for (question, power) in [
            (about_terminal("http://hub.test"), "command"),
            (about_agents("http://hub.test"), "command"),
            (about_folders("http://hub.test"), "deleted"),
            (about_mirror("http://hub.test"), "one-time codes"),
        ] {
            assert!(question.text.contains("http://hub.test"));
            assert!(question.text.contains(power));
            assert!(!question.text.contains("  "));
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
