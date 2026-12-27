use tauri::AppHandle;

use super::reader::{Shown, Source};
use crate::{
    error::{Error, Result},
    words::Reason,
};

const NOT_HERE: &str = "only Windows needs a program that reads notifications";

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
        return Err(Error::Mirror(Reason::MacHidesNotifications));
    }
    Ok(())
}
