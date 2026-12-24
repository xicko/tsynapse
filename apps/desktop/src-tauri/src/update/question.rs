use tauri::{AppHandle, Manager, async_runtime::spawn_blocking};

use super::Updates;
use crate::{
    click::{self, Answer},
    window,
};

const TITLE: &str = "Do you want to update tsynapse?";
const NOW: &str = "Update now";
const LATER: &str = "Later";

pub fn ask(app: &AppHandle, release: &str, is_by_itself: bool) {
    let (app, body) = (app.clone(), body(release, is_by_itself));
    spawn_blocking(move || match click::ask(&app, TITLE, &body, NOW, LATER) {
        Ok(answer) => follow(&app, answer),
        Err(error) => log::error!("the question about the update could not be shown: {error}"),
    });
}

fn follow(app: &AppHandle, answer: Answer) {
    let updates = app.state::<Updates>();
    match answer {
        Answer::Yes => updates.install(),
        Answer::No => updates.later(),
        Answer::Open => window::show(app),
        Answer::Nothing => {}
    }
}

fn body(release: &str, is_by_itself: bool) -> String {
    if is_by_itself {
        format!(
            "Version {release} is ready. Without an answer it is installed while the window is closed."
        )
    } else {
        format!("Version {release} is on your hub.")
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_question_says_what_happens_without_an_answer() {
        assert!(body("two", true).contains("Without an answer it is installed"));
        assert_eq!(body("two", false), "Version two is on your hub.");
    }
}
