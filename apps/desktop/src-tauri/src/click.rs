use std::sync::Arc;

use tauri::{AppHandle, Manager};
use tauri_plugin_opener::OpenerExt;

use crate::{desktop::Desktop, errand::Errands, error::Result, node::About, window};

const RECEIVED: &str = "received";

#[cfg(not(target_os = "macos"))]
pub use elsewhere::{listen, show};
#[cfg(target_os = "macos")]
pub use on_a_mac::{listen, show};

pub fn open_receive_folder(app: &AppHandle) -> Result<()> {
    let folder = app.state::<Arc<Desktop>>().receive_folder()?;
    app.opener().open_path(folder, None::<&str>)?;
    Ok(())
}

fn open(app: &AppHandle, about: Option<About>) {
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
    use notify_rust::{Notification, NotificationResponse, set_application};
    use tauri::{AppHandle, Manager};
    use tokio::sync::Semaphore;

    use super::open;
    use crate::{error::Result, node::About, notify};

    const MOST: usize = 20;
    const WHILE_DEVELOPING: &str = "com.apple.Terminal";

    struct Places(Semaphore);

    pub fn listen(app: &AppHandle) {
        app.manage(Places(Semaphore::new(MOST)));
        let name = if tauri::is_dev() {
            WHILE_DEVELOPING
        } else {
            &app.config().identifier
        };
        if let Err(error) = set_application(name) {
            log::warn!("messages do not carry the name of the app: {error}");
        }
    }

    pub fn show(app: &AppHandle, title: &str, body: &str, about: Option<About>) -> Result<()> {
        let places = app.state::<Places>();
        let Ok(_place) = places.0.try_acquire() else {
            return notify::show(app, title, body);
        };
        if is_clicked(title, body)? {
            open(app, about);
        }
        Ok(())
    }

    fn is_clicked(title: &str, body: &str) -> Result<bool> {
        let (title, body) = notify::texts(title, body);
        let mut clicked = false;
        Notification::new()
            .summary(&title)
            .body(&body)
            .show()?
            .wait_for_response(|response: &NotificationResponse| {
                clicked = matches!(response, NotificationResponse::Default);
            })?;
        Ok(clicked)
    }
}

#[cfg(not(target_os = "macos"))]
mod elsewhere {
    use tauri::AppHandle;
    use tauri_plugin_notification::NotificationExt;

    use super::open;
    use crate::{error::Result, node::About, notify};

    const ABOUT: &str = "about";

    pub fn listen(app: &AppHandle) {
        let owner = app.clone();
        let heard = app.notification().on_action(move |performed| {
            let about = performed
                .notification()
                .and_then(|message| message.extra().get(ABOUT))
                .and_then(|about| serde_json::from_value(about.clone()).ok());
            open(&owner, about);
        });
        if let Err(error) = heard {
            log::error!("a click on a message is not heard: {error}");
        }
    }

    pub fn show(app: &AppHandle, title: &str, body: &str, about: Option<About>) -> Result<()> {
        notify::builder(app, title, body)
            .extra(ABOUT, about)
            .show()?;
        Ok(())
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
    fn what_a_message_is_about_reaches_the_page_as_it_came() {
        let line = r#"{"category":"agents","approvalId":"q1","sessionId":"s1"}"#;
        assert_eq!(serde_json::to_string(&about(line)).unwrap(), line);
    }
}
