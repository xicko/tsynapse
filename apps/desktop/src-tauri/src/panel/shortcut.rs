use std::{str::FromStr, sync::Arc};

use serde::Serialize;
use tauri::{AppHandle, Manager, Wry};
use tauri_plugin_global_shortcut::{
    Builder, Error as KeysError, GlobalShortcut, GlobalShortcutExt, Modifiers, Shortcut,
    ShortcutState,
};

use super::Part;
use crate::{
    desktop::Desktop,
    error::{Error, Result},
    settings::PanelChoices,
};

const WAYLAND: &str = "This desktop uses Wayland, where no app can wait for keys.";
const TAKEN: &str = "Another program uses these keys. Choose others in the settings.";

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize)]
pub struct Problems {
    now: Option<&'static str>,
    copied: Option<&'static str>,
}

fn check(keys: &str) -> Result<Shortcut> {
    let shortcut = Shortcut::from_str(keys).map_err(KeysError::from)?;
    let commands = Modifiers::CONTROL | Modifiers::ALT | Modifiers::SUPER;
    if shortcut.mods.intersects(commands) {
        Ok(shortcut)
    } else {
        Err(Error::PlainKey)
    }
}

pub fn choose(choices: &mut PanelChoices, part: Part, keys: Option<String>) -> Result<()> {
    if let Some(keys) = &keys {
        let wanted = check(keys)?;
        let others = choices.keys_of(part.other()).map(check);
        if others.is_some_and(|others| others.is_ok_and(|others| others == wanted)) {
            return Err(Error::KeysOfTheOtherPart);
        }
    }
    choices.choose(part, keys);
    Ok(())
}

pub fn about(app: AppHandle) -> impl Fn() + Send + Sync {
    move || {
        let there = app.clone();
        if let Err(error) = app.run_on_main_thread(move || follow(&there)) {
            log::warn!("the keys of the panel did not change: {error}");
        }
    }
}

pub fn follow(app: &AppHandle) {
    let Some(desktop) = app.try_state::<Arc<Desktop>>() else {
        return;
    };
    if let Err(error) = forget_all(app) {
        log::warn!("the former keys still open the panel: {error}");
    }
    let keys = desktop.keys_of_the_panel();
    let problem_of = |part| problem_with(app, part, keys.keys_of(part)?);
    desktop.show_shortcut_problems(Problems {
        now: problem_of(Part::Now),
        copied: problem_of(Part::Copied),
    });
}

fn problem_with(app: &AppHandle, part: Part, keys: &str) -> Option<&'static str> {
    if !super::is_possible() {
        return Some(WAYLAND);
    }
    match listen(app, part, keys) {
        Ok(()) => None,
        Err(error) => {
            log::warn!("no keys open the panel at {part:?}: {error}");
            Some(TAKEN)
        }
    }
}

fn forget_all(app: &AppHandle) -> Result<()> {
    if let Some(known) = app.try_state::<GlobalShortcut<Wry>>() {
        known.unregister_all()?;
    }
    Ok(())
}

fn listen(app: &AppHandle, part: Part, keys: &str) -> Result<()> {
    let shortcut = check(keys)?;
    if app.try_state::<GlobalShortcut<Wry>>().is_none() {
        app.plugin(Builder::new().build())?;
    }
    app.global_shortcut()
        .on_shortcut(shortcut, move |app, _, event| {
            if event.state == ShortcutState::Pressed {
                super::toggle(app, part);
            }
        })?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_usual_keys_are_known() {
        let usual = PanelChoices::default();
        assert!(check(usual.keys_of(Part::Copied).unwrap()).is_ok());
        assert_eq!(
            usual.keys_of(Part::Now).is_some(),
            cfg!(target_os = "macos")
        );
        assert!(
            usual
                .keys_of(Part::Now)
                .is_none_or(|keys| check(keys).is_ok())
        );
        assert!(check("Ctrl+Alt+KeyV").is_ok());
        assert!(check("Shift+Cmd+Digit1").is_ok());
    }

    #[test]
    fn a_key_that_somebody_types_opens_nothing() {
        assert!(matches!(check("Shift+KeyC"), Err(Error::PlainKey)));
        assert!(matches!(check("KeyC"), Err(Error::PlainKey)));
        assert!(matches!(check("Ctrl+Nothing"), Err(Error::Keys(_))));
        assert!(check("").is_err());
    }

    #[test]
    fn each_part_has_keys_of_its_own() {
        let mut choices = PanelChoices::default();
        let mut choose = |part, keys: Option<&str>| {
            choose(&mut choices, part, keys.map(Into::into))?;
            Ok::<_, Error>(choices.keys_of(part).map(str::to_owned))
        };
        assert_eq!(
            choose(Part::Now, Some("Ctrl+Alt+V")).unwrap().as_deref(),
            Some("Ctrl+Alt+V")
        );
        assert!(matches!(
            choose(Part::Copied, Some("Alt+Ctrl+KeyV")),
            Err(Error::KeysOfTheOtherPart)
        ));
        assert_eq!(choose(Part::Now, None).unwrap(), None);
        assert!(choose(Part::Copied, Some("Alt+Ctrl+KeyV")).is_ok());
        assert!(matches!(
            choose(Part::Copied, Some("Shift+KeyV")),
            Err(Error::PlainKey)
        ));
    }
}
