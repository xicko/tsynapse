use std::{
    collections::VecDeque,
    hash::{DefaultHasher, Hash, Hasher},
    sync::{Mutex, PoisonError},
};

use tauri::{AppHandle, Manager};
use windows::{
    Data::Xml::Dom::XmlDocument,
    Foundation::TypedEventHandler,
    UI::Notifications::{
        ToastDismissalReason, ToastDismissedEventArgs, ToastNotification, ToastNotificationManager,
    },
    core::{HSTRING, Ref},
};

use crate::{
    click::{open, say_read},
    error::Result,
    node::{About, Reading},
    shown::{Card, Gone, Shown},
};

const GROUP: &str = "news";
const WHILE_DEVELOPING: &str =
    r"{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe";
const LOOK: &str = r#"<toast><visual><binding template="ToastGeneric"><text/><text/></binding></visual><audio silent="true"/></toast>"#;
const MOST_HEARD: usize = 50;

#[derive(Default)]
struct Heard(Mutex<VecDeque<ToastNotification>>);

impl Heard {
    fn keep(&self, toast: ToastNotification) {
        let mut kept = self.0.lock().unwrap_or_else(PoisonError::into_inner);
        if kept.len() >= MOST_HEARD {
            kept.pop_front();
        }
        kept.push_back(toast);
    }
}

pub fn listen(app: &AppHandle) {
    app.manage(Heard::default());
}

pub fn show(app: &AppHandle, card: &Card, about: Option<About>) -> Result<()> {
    let toast = ToastNotification::CreateToastNotification(&drawn(card)?)?;
    toast.SetTag(&tag_of(&card.name))?;
    toast.SetGroup(&HSTRING::from(GROUP))?;
    let (owner, clicked) = (app.clone(), card.clone());
    toast.Activated(&TypedEventHandler::new(move |_, _| {
        owner.state::<Shown>().end(&clicked);
        say_read(&owner, Reading::Opened(&clicked.name));
        open(&owner, about.clone());
        Ok(())
    }))?;
    let (owner, closed) = (app.clone(), card.clone());
    toast.Dismissed(&TypedEventHandler::new(
        move |_, dismissed: Ref<'_, ToastDismissedEventArgs>| {
            let reason = dismissed.ok()?.Reason()?;
            if reason == ToastDismissalReason::UserCanceled && owner.state::<Shown>().end(&closed) {
                say_read(&owner, Reading::Closed(&closed.name));
            }
            Ok(())
        },
    ))?;
    ToastNotificationManager::CreateToastNotifierWithId(&own_id(app))?.Show(&toast)?;
    app.state::<Heard>().keep(toast);
    Ok(())
}

pub fn take_away(app: &AppHandle, name: &str, _gone: Option<&Gone>) -> Result<()> {
    ToastNotificationManager::History()?.RemoveGroupedTagWithId(
        &tag_of(name),
        &HSTRING::from(GROUP),
        &own_id(app),
    )?;
    Ok(())
}

fn drawn(card: &Card) -> Result<XmlDocument> {
    let document = XmlDocument::new()?;
    document.LoadXml(&HSTRING::from(LOOK))?;
    let texts = document.GetElementsByTagName(&HSTRING::from("text"))?;
    texts.Item(0)?.SetInnerText(&HSTRING::from(&card.title))?;
    texts.Item(1)?.SetInnerText(&HSTRING::from(&card.body))?;
    Ok(document)
}

fn tag_of(name: &str) -> HSTRING {
    let mut hasher = DefaultHasher::new();
    name.hash(&mut hasher);
    HSTRING::from(format!("{:016x}", hasher.finish()))
}

fn own_id(app: &AppHandle) -> HSTRING {
    if tauri::is_dev() {
        return HSTRING::from(WHILE_DEVELOPING);
    }
    HSTRING::from(&app.config().identifier)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_name_of_any_length_makes_a_short_tag() {
        let tag = tag_of(&"notification:".repeat(20));
        assert_eq!(tag.len(), 16);
        assert_eq!(tag, tag_of(&"notification:".repeat(20)));
        assert_ne!(tag, tag_of("notification:"));
    }
}
