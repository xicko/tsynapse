use tauri::AppHandle;
use tauri_plugin_notification::NotificationExt;

use crate::{error::Result, text::shorten};

const LONGEST_TITLE: usize = 100;
const LONGEST_BODY: usize = 400;

pub fn show(app: &AppHandle, title: &str, body: &str) -> Result<()> {
    app.notification()
        .builder()
        .title(one_line(title, LONGEST_TITLE))
        .body(one_line(body, LONGEST_BODY))
        .show()?;
    Ok(())
}

fn one_line(text: &str, longest: usize) -> String {
    let words = text.split_whitespace().collect::<Vec<_>>().join(" ");
    shorten(&words, longest)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_notification_is_short_and_on_one_line() {
        assert_eq!(one_line("  Two\n\nlines\t", 100), "Two lines");
        let long = one_line(&"ө".repeat(1000), LONGEST_BODY);
        assert_eq!(long.chars().count(), LONGEST_BODY);
        assert!(long.ends_with('…'));
    }
}
