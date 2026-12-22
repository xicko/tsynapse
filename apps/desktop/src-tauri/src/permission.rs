use tauri::{WebviewWindow, async_runtime::channel};
use tauri_plugin_dialog::{DialogExt, FilePath, MessageDialogButtons, MessageDialogKind};

use crate::{
    desktop::Desktop,
    error::{Error, Result},
    settings::Settings,
};

pub struct Question {
    title: &'static str,
    text: String,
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

pub async fn grant(
    window: &WebviewWindow,
    desktop: &Desktop,
    question: impl FnOnce(&str) -> Question,
    turn_on: impl FnOnce(&mut Settings) -> Result<()>,
) -> Result<()> {
    let hub = desktop.settings().hub.ok_or(Error::NoHub)?;
    if ask(window, question(&hub)).await {
        desktop.change(|settings| turn_on_for(&hub, settings, turn_on))?;
    }
    Ok(())
}

fn turn_on_for(
    hub: &str,
    settings: &mut Settings,
    turn_on: impl FnOnce(&mut Settings) -> Result<()>,
) -> Result<()> {
    if settings.hub.as_deref() != Some(hub) {
        return Err(Error::AnotherHub);
    }
    turn_on(settings)
}

async fn ask(window: &WebviewWindow, question: Question) -> bool {
    let (sender, mut answers) = channel(1);
    window
        .dialog()
        .message(question.text)
        .title(question.title)
        .kind(MessageDialogKind::Warning)
        .buttons(MessageDialogButtons::OkCancelCustom(
            "Allow".into(),
            "Cancel".into(),
        ))
        .parent(window)
        .show(move |allowed| {
            let _ = sender.try_send(allowed);
        });
    answers.recv().await.unwrap_or_default()
}

pub async fn choose_folder(window: &WebviewWindow) -> Result<Option<String>> {
    let (sender, mut answers) = channel(1);
    window
        .dialog()
        .file()
        .set_title("Choose a folder that agents may work in")
        .set_parent(window)
        .pick_folder(move |folder| {
            let _ = sender.try_send(folder);
        });
    answers
        .recv()
        .await
        .flatten()
        .map(|folder| folder_name(&folder))
        .transpose()
}

fn folder_name(folder: &FilePath) -> Result<String> {
    folder
        .as_path()
        .and_then(|path| path.to_str())
        .filter(|name| !name.contains(','))
        .map(ToOwned::to_owned)
        .ok_or(Error::AgentFolderName)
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
        let mut settings = Settings {
            hub: Some("http://other.test".into()),
            ..Settings::default()
        };
        let refused = turn_on_for("http://hub.test", &mut settings, allow);
        assert!(matches!(refused, Err(Error::AnotherHub)));
        assert!(!settings.terminal);
        settings.hub = Some("http://hub.test".into());
        turn_on_for("http://hub.test", &mut settings, allow).unwrap();
        assert!(settings.terminal);
    }

    #[test]
    fn the_question_names_the_hub_and_what_it_allows() {
        for question in [
            about_terminal("http://hub.test"),
            about_agents("http://hub.test"),
        ] {
            assert!(question.text.contains("http://hub.test"));
            assert!(question.text.contains("command"));
            assert!(!question.text.contains("  "));
        }
    }

    #[test]
    fn a_folder_that_the_node_would_read_as_two_is_refused() {
        let name = |path: &str| folder_name(&FilePath::Path(PathBuf::from(path)));
        assert_eq!(name("/work/one two").unwrap(), "/work/one two");
        assert!(matches!(name("/work/a,/"), Err(Error::AgentFolderName)));
    }
}
