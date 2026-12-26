use std::{str::FromStr, sync::Arc};

use tauri::{AppHandle, Manager, Wry};
use tauri_plugin_global_shortcut::{
    Builder, Error as KeysError, GlobalShortcut, GlobalShortcutExt, Modifiers, Shortcut,
    ShortcutState,
};

use super::Part;
use crate::{
    desktop::Desktop,
    error::{Error, Result},
};

const WAYLAND: &str = "This desktop uses Wayland, where no app can wait for keys.";
const TAKEN: &str = "Another program uses these keys. Choose others in the settings.";

pub fn check(keys: &str) -> Result<Shortcut> {
    let shortcut = Shortcut::from_str(keys).map_err(KeysError::from)?;
    let commands = Modifiers::CONTROL | Modifiers::ALT | Modifiers::SUPER;
    if shortcut.mods.intersects(commands) {
        Ok(shortcut)
    } else {
        Err(Error::PlainKey)
    }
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
    if let Some(desktop) = app.try_state::<Arc<Desktop>>() {
        let keys = desktop.keys_of_the_panel();
        desktop.show_shortcut_problem(problem_with(app, keys.as_deref()));
    }
}

fn problem_with(app: &AppHandle, keys: Option<&str>) -> Option<&'static str> {
    if keys.is_some() && !super::is_possible() {
        return Some(WAYLAND);
    }
    match listen(app, keys) {
        Ok(()) => None,
        Err(error) => {
            log::warn!("no keys open the panel: {error}");
            Some(TAKEN)
        }
    }
}

fn listen(app: &AppHandle, keys: Option<&str>) -> Result<()> {
    if app.try_state::<GlobalShortcut<Wry>>().is_none() {
        if keys.is_none() {
            return Ok(());
        }
        app.plugin(Builder::new().build())?;
    }
    let known = app.global_shortcut();
    known.unregister_all()?;
    if let Some(keys) = keys {
        known.on_shortcut(check(keys)?, |app, _, event| {
            if event.state == ShortcutState::Pressed {
                super::toggle(app, Part::Copied);
            }
        })?;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::settings::PanelChoices;

    #[test]
    fn the_usual_keys_are_known() {
        assert!(check(&PanelChoices::default().shortcut.unwrap()).is_ok());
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
}
