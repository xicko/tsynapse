use tauri::{AppHandle, WebviewWindow, async_runtime::channel};
use tauri_plugin_dialog::{
    DialogExt, MessageDialogButtons, MessageDialogKind, MessageDialogResult,
};

use crate::words::words;

pub struct Question {
    pub title: &'static str,
    pub text: String,
    pub no: &'static str,
    pub yes: &'static str,
}

pub async fn agrees(app: &AppHandle, over: Option<&WebviewWindow>, question: Question) -> bool {
    let (sender, mut answers) = channel(1);
    let yes = question.yes;
    let mut dialog = app
        .dialog()
        .message(question.text)
        .title(question.title)
        .kind(MessageDialogKind::Warning)
        .buttons(buttons(question.no, yes));
    if let Some(window) = over {
        dialog = dialog.parent(window);
    }
    dialog.show_with_result(move |answer| {
        let _ = sender.try_send(is_yes(&answer, yes));
    });
    answers.recv().await.unwrap_or_default()
}

fn buttons(no: &str, yes: &str) -> MessageDialogButtons {
    MessageDialogButtons::YesNoCancelCustom(no.into(), yes.into(), words().cancel.into())
}

fn is_yes(answer: &MessageDialogResult, yes: &str) -> bool {
    matches!(answer, MessageDialogResult::Custom(label) if label == yes)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_key_that_was_meant_for_something_else_never_agrees() {
        let MessageDialogButtons::YesNoCancelCustom(return_key, allow, space_key) =
            buttons("Keep it off", "Allow")
        else {
            unreachable!();
        };
        let answer = |label: String| is_yes(&MessageDialogResult::Custom(label), "Allow");
        assert!(answer(allow));
        assert!(!answer(return_key), "the first button is the default one");
        assert!(!answer(space_key), "macOS puts the focus on the last one");
        for closed in [
            MessageDialogResult::Cancel,
            MessageDialogResult::No,
            MessageDialogResult::Ok,
            MessageDialogResult::Yes,
        ] {
            assert!(!is_yes(&closed, "Allow"));
        }
    }
}
