use std::sync::Arc;

use tauri::{AppHandle, Manager};
use tauri_plugin_opener::OpenerExt;

use crate::{
    clipboard::Item,
    desktop::Desktop,
    errand::Errands,
    error::Result,
    node::{About, Code, Reading},
    window,
};

const RECEIVED: &str = "received";
#[cfg(not(target_os = "macos"))]
pub const COPY: &str = "copy";

#[cfg(not(target_os = "macos"))]
pub use elsewhere::{ask, listen, show, take_away, tell};
#[cfg(target_os = "macos")]
pub use on_a_mac::{ask, listen, show, take_away, tell};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Answer {
    Yes,
    No,
    Open,
    Nothing,
}

pub fn open_receive_folder(app: &AppHandle) -> Result<()> {
    let folder = app.state::<Arc<Desktop>>().receive_folder()?;
    app.opener().open_path(folder, None::<&str>)?;
    Ok(())
}

pub fn say_read(app: &AppHandle, reading: Reading<'_>) {
    if let Some(desktop) = app.try_state::<Arc<Desktop>>() {
        desktop.say_read(reading);
    }
}

pub fn copy(app: &AppHandle, name: &str, code: &Code) {
    let Some(desktop) = app.try_state::<Arc<Desktop>>() else {
        return;
    };
    match desktop.take(&Item::Text(code.text.clone()), Some(code.seconds_left)) {
        Ok(_) => desktop.say_read(Reading::Opened(name)),
        Err(error) => log::error!("a code was not copied: {error}"),
    }
}

pub fn open(app: &AppHandle, about: Option<About>) {
    if let Some(page) = about.as_ref().and_then(About::page) {
        window::open_in_browser(app, &page);
        return;
    }
    if about.as_ref().is_some_and(is_a_received_file) {
        match open_receive_folder(app) {
            Ok(()) => return,
            Err(error) => log::warn!("the folder of a received file did not open: {error}"),
        }
    }
    window::show(app);
    if let Some(about) = about {
        app.state::<Errands>().open(about);
    }
}

fn is_a_received_file(about: &About) -> bool {
    about.category == RECEIVED
}

#[cfg(target_os = "macos")]
mod on_a_mac {
    use notify_rust::set_application;
    use tauri::{AppHandle, Manager};
    use tokio::sync::Semaphore;

    use super::{Answer, copy, open, say_read};
    use crate::{
        center::{self, End, Message},
        closing::Closing,
        error::Result,
        node::{About, Code, Reading},
        notify,
        shown::{Card, Shown},
        words::words,
    };

    const MOST: usize = 20;
    const WHILE_DEVELOPING: &str = "com.apple.Terminal";

    struct Places(Semaphore);

    pub fn listen(app: &AppHandle) {
        app.manage(Places(Semaphore::new(MOST)));
        app.manage(Closing::default());
        let name = if tauri::is_dev() {
            WHILE_DEVELOPING
        } else {
            &app.config().identifier
        };
        if let Err(error) = set_application(name) {
            log::warn!("messages do not carry the name of the app: {error}");
        }
        center::listen();
    }

    pub fn show(
        app: &AppHandle,
        card: &Card,
        about: Option<About>,
        code: Option<Code>,
    ) -> Result<()> {
        let mut message = Message::of(card);
        let places = app.state::<Places>();
        let Ok(_place) = places.0.try_acquire() else {
            center::deliver(&message);
            return Ok(());
        };
        message.button = code.is_some().then_some(words().copy);
        let closing = app.state::<Closing>();
        let end = center::ask(&message, &closing);
        let was_still_there = app.state::<Shown>().end(card);
        match (end, &code) {
            (End::Button, Some(code)) => copy(app, &card.name, code),
            (End::Opened, _) => {
                say_read(app, Reading::Opened(&card.name));
                open(app, about);
            }
            (End::Removed, _) if was_still_there && closing.is_by_hand() => {
                say_read(app, Reading::Closed(&card.name));
            }
            _ => {}
        }
        Ok(())
    }

    pub fn tell(_app: &AppHandle, title: &str, body: &str) -> Result<()> {
        center::deliver(&Message::new(title, body));
        Ok(())
    }

    pub fn take_away(_app: &AppHandle, _name: &str, gone: Option<&Card>) -> Result<()> {
        if let Some(gone) = gone {
            center::remove(gone);
        }
        Ok(())
    }

    pub fn ask(app: &AppHandle, title: &str, body: &str, yes: &str, no: &str) -> Result<Answer> {
        let places = app.state::<Places>();
        let Ok(_place) = places.0.try_acquire() else {
            notify::show(app, title, body)?;
            return Ok(Answer::Nothing);
        };
        let (title, body) = notify::texts(title, body);
        let message = Message {
            button: Some(yes),
            refusal: Some(no),
            ..Message::new(&title, &body)
        };
        Ok(meaning_of(center::ask(&message, &app.state::<Closing>())))
    }

    fn meaning_of(end: End) -> Answer {
        match end {
            End::Button => Answer::Yes,
            End::Refused => Answer::No,
            End::Opened => Answer::Open,
            End::Removed | End::Nothing => Answer::Nothing,
        }
    }

    #[cfg(test)]
    mod tests {
        use super::*;

        #[test]
        fn only_a_press_on_the_button_is_a_no() {
            assert_eq!(meaning_of(End::Button), Answer::Yes);
            assert_eq!(meaning_of(End::Opened), Answer::Open);
            assert_eq!(meaning_of(End::Refused), Answer::No);
            assert_eq!(meaning_of(End::Removed), Answer::Nothing);
        }
    }
}

#[cfg(not(target_os = "macos"))]
mod elsewhere {
    use notify_rust::{Notification, NotificationResponse, Timeout};
    use tauri::AppHandle;
    #[cfg(not(windows))]
    use tauri::Manager;
    use tauri_plugin_notification::NotificationExt;
    #[cfg(not(windows))]
    use tauri_plugin_notification::{Action, ActionType};

    use super::{Answer, open};
    #[cfg(not(windows))]
    use super::{COPY, copy, say_read};
    #[cfg(windows)]
    use crate::toast;
    #[cfg(windows)]
    pub use crate::toast::{show, take_away};
    use crate::{error::Result, notify};
    #[cfg(not(windows))]
    use crate::{
        node::{About, Code, Reading},
        shown::{Card, Shown},
        words::words,
    };

    #[cfg(not(windows))]
    const CODE: &str = "code";
    const ABOUT: &str = "about";
    #[cfg(not(windows))]
    const NAME: &str = "name";
    const YES: &str = "yes";
    const NO: &str = "no";

    pub fn listen(app: &AppHandle) {
        let owner = app.clone();
        let heard = app.notification().on_action(move |performed| {
            let extra = |name| performed.notification()?.extra().get(name);
            #[cfg(not(windows))]
            if let Some(name) = extra(NAME).and_then(|name| name.as_str()) {
                owner.state::<Shown>().take(name);
                if performed.action_id() == COPY {
                    let code = extra(CODE)
                        .and_then(|code| serde_json::from_value::<Code>(code.clone()).ok());
                    if let Some(code) = code {
                        copy(&owner, name, &code);
                    }
                    return;
                }
                say_read(&owner, Reading::Opened(name));
            }
            let about = extra(ABOUT).and_then(|about| serde_json::from_value(about.clone()).ok());
            open(&owner, about);
        });
        if let Err(error) = heard {
            log::error!("a click on a message is not heard: {error}");
        }
        #[cfg(windows)]
        toast::listen(app);
    }

    #[cfg(not(windows))]
    pub fn show(
        app: &AppHandle,
        card: &Card,
        about: Option<About>,
        code: Option<Code>,
    ) -> Result<()> {
        let mut message = app
            .notification()
            .builder()
            .id(card.number)
            .title(&card.title)
            .body(&card.body)
            .extra(ABOUT, about)
            .extra(NAME, &card.name);
        if let Some(code) = code {
            let copy = Action::builder(COPY, words().copy).build();
            let buttons = ActionType::builder(CODE).actions(vec![copy]).build();
            app.notification().register_action_types(vec![buttons])?;
            message = message.action_type_id(CODE).extra(CODE, code);
        }
        message.show()?;
        Ok(())
    }

    pub fn tell(app: &AppHandle, title: &str, body: &str) -> Result<()> {
        app.notification()
            .builder()
            .title(title)
            .body(body)
            .show()?;
        Ok(())
    }

    #[cfg(not(windows))]
    pub fn take_away(app: &AppHandle, _name: &str, gone: Option<&Card>) -> Result<()> {
        if let Some(gone) = gone {
            app.notification().remove_active(vec![gone.number])?;
        }
        Ok(())
    }

    pub fn ask(app: &AppHandle, title: &str, body: &str, yes: &str, no: &str) -> Result<Answer> {
        let (title, body) = notify::texts(title, body);
        let mut answer = Answer::Nothing;
        signed_by(app, &mut Notification::new())
            .summary(&title)
            .body(&body)
            .action(YES, yes)
            .action(NO, no)
            .timeout(Timeout::Never)
            .show()?
            .wait_for_response(|response: &NotificationResponse| answer = meaning_of(response))?;
        Ok(answer)
    }

    #[cfg(windows)]
    fn signed_by<'a>(app: &AppHandle, message: &'a mut Notification) -> &'a mut Notification {
        if tauri::is_dev() {
            return message;
        }
        message.app_id(&app.config().identifier)
    }

    #[cfg(not(windows))]
    fn signed_by<'a>(app: &AppHandle, message: &'a mut Notification) -> &'a mut Notification {
        message.appname(&app.package_info().name)
    }

    fn meaning_of(response: &NotificationResponse) -> Answer {
        match response {
            NotificationResponse::Action(button) if button == YES => Answer::Yes,
            NotificationResponse::Action(button) if button == NO => Answer::No,
            NotificationResponse::Default => Answer::Open,
            _ => Answer::Nothing,
        }
    }

    #[cfg(test)]
    mod tests {
        use notify_rust::CloseReason;

        use super::*;

        #[test]
        fn only_a_button_is_a_yes_or_a_no() {
            let action = |button: &str| meaning_of(&NotificationResponse::Action(button.into()));
            assert_eq!(action(YES), Answer::Yes);
            assert_eq!(action(NO), Answer::No);
            assert_eq!(action("other"), Answer::Nothing);
            assert_eq!(meaning_of(&NotificationResponse::Default), Answer::Open);
            for reason in [CloseReason::Dismissed, CloseReason::Expired] {
                assert_eq!(
                    meaning_of(&NotificationResponse::Closed(reason)),
                    Answer::Nothing
                );
            }
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn about(json: &str) -> About {
        serde_json::from_str(json).unwrap()
    }

    #[test]
    fn only_a_received_file_opens_its_folder() {
        assert!(is_a_received_file(&about(r#"{"category":"received"}"#)));
        assert!(!is_a_received_file(&about(
            r#"{"category":"files","fileId":"one"}"#
        )));
    }

    #[test]
    fn only_a_page_that_was_sent_opens_in_the_browser() {
        let page = |json: &str| about(json).page().map(String::from);
        assert_eq!(
            page(r#"{"category":"page","url":"https://example.com/a"}"#).as_deref(),
            Some("https://example.com/a")
        );
        for other in [
            r#"{"category":"page"}"#,
            r#"{"category":"page","url":"file:///etc/passwd"}"#,
            r#"{"category":"agents","url":"https://example.com/a"}"#,
        ] {
            assert_eq!(page(other), None, "{other}");
        }
    }

    #[test]
    fn what_a_message_is_about_reaches_the_page_as_it_came() {
        let line = r#"{"category":"agents","approvalId":"q1","sessionId":"s1"}"#;
        assert_eq!(serde_json::to_string(&about(line)).unwrap(), line);
    }
}
