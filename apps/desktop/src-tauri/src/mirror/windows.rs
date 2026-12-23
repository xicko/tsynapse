use std::time::Duration;

use tauri::{
    AppHandle,
    async_runtime::{channel, spawn_blocking},
};
use tokio::time::sleep;
use windows::{
    UI::Notifications::{
        KnownNotificationBindings,
        Management::{UserNotificationListener, UserNotificationListenerAccessStatus},
        NotificationKinds, UserNotification,
    },
    core::Result as WindowsResult,
};

use super::reader::{Shown, Source};
use crate::{
    error::{Error, Result},
    notify,
};

const REFUSED: &str = "Windows does not let this app read notifications. Allow it in the Windows \
                       settings under Privacy & security, Notifications";
const SEES_NOTHING: &str = "Windows shows this app no notifications, although it may read them. \
                            For that this version of Windows wants an app that is installed from \
                            a signed package, and this one is not";
const TRIES: usize = 10;
const BETWEEN_TRIES: Duration = Duration::from_millis(500);

pub struct Listener(UserNotificationListener);

pub fn open() -> std::result::Result<Listener, String> {
    UserNotificationListener::Current()
        .map(Listener)
        .map_err(|error| failed(&error))
}

impl Source for Listener {
    fn read(&mut self) -> std::result::Result<Vec<Shown>, String> {
        let status = self.0.GetAccessStatus().map_err(|error| failed(&error))?;
        if status != UserNotificationListenerAccessStatus::Allowed {
            return Err(REFUSED.into());
        }
        let shown = self
            .0
            .GetNotificationsAsync(NotificationKinds::Toast)
            .and_then(|reading| reading.join())
            .map_err(|error| failed(&error))?;
        Ok(shown
            .into_iter()
            .filter_map(|notification| describe(&notification).ok())
            .collect())
    }
}

fn failed(error: &windows::core::Error) -> String {
    format!("Windows could not read the notifications: {error}")
}

fn describe(notification: &UserNotification) -> WindowsResult<Shown> {
    let app = notification.AppInfo()?;
    let name = app.DisplayInfo().and_then(|info| info.DisplayName());
    let texts = notification
        .Notification()?
        .Visual()?
        .GetBinding(&KnownNotificationBindings::ToastGeneric()?)?
        .GetTextElements()?;
    Ok(Shown {
        id: notification.Id()?,
        created: notification.CreationTime()?.UniversalTime,
        app_id: app.AppUserModelId()?.to_string(),
        app_name: name.unwrap_or_default().to_string(),
        texts: texts
            .into_iter()
            .filter_map(|element| element.Text().ok())
            .map(|text| text.to_string())
            .collect(),
    })
}

pub async fn prove(app: &AppHandle) -> Result<()> {
    if request_access(app).await != Some(UserNotificationListenerAccessStatus::Allowed) {
        return Err(Error::Mirror(REFUSED));
    }
    if sees_something().await {
        return Ok(());
    }
    notify::show(
        app,
        "Notifications of this computer",
        "This one checks that tsynapse can read them.",
    )?;
    for _ in 0..TRIES {
        sleep(BETWEEN_TRIES).await;
        if sees_something().await {
            return Ok(());
        }
    }
    Err(Error::Mirror(SEES_NOTHING))
}

async fn request_access(app: &AppHandle) -> Option<UserNotificationListenerAccessStatus> {
    let (sender, mut requests) = channel(1);
    app.run_on_main_thread(move || {
        let request =
            UserNotificationListener::Current().and_then(|listener| listener.RequestAccessAsync());
        let _ = sender.try_send(request);
    })
    .ok()?;
    let request = requests.recv().await?;
    match async { request?.await }.await {
        Ok(status) => Some(status),
        Err(error) => {
            log::warn!("Windows could not ask for access to the notifications: {error}");
            None
        }
    }
}

async fn sees_something() -> bool {
    let look = || {
        UserNotificationListener::Current()?
            .GetNotificationsAsync(NotificationKinds::Toast)?
            .join()?
            .Size()
    };
    spawn_blocking(look)
        .await
        .is_ok_and(|seen: WindowsResult<u32>| seen.is_ok_and(|count| count > 0))
}
