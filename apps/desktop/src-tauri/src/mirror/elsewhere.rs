use tauri::AppHandle;

use super::reader::{Shown, Source};
use crate::error::{Error, Result};

const NOT_HERE: &str = "only Windows needs a program that reads notifications";
const NOT_ON_A_MAC: &str = "macOS does not let any app read the notifications of other apps";

pub struct Nothing;

impl Source for Nothing {
    fn read(&mut self) -> std::result::Result<Vec<Shown>, String> {
        Err(NOT_HERE.into())
    }
}

pub fn open() -> std::result::Result<Nothing, String> {
    Ok(Nothing)
}

pub async fn prove(_: &AppHandle) -> Result<()> {
    if cfg!(target_os = "macos") {
        return Err(Error::Mirror(NOT_ON_A_MAC));
    }
    Ok(())
}
