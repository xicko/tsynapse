use std::sync::{
    Mutex,
    atomic::{AtomicBool, Ordering::SeqCst},
};

use tempfile::{TempDir, tempdir};
use tokio::net::TcpListener;

use super::*;
use crate::camera::{
    bell::testing::{KEY, answer, hang},
    made_up,
};

const SHOW: &str = r#"{"show":{"number":1,"lookers":[{"login":"ann","device":"phone"}]}}"#;
const OPEN: &str =
    r#"{"open":{"number":2,"cameraId":"made-up","longestSide":640,"framesPerSecond":10}}"#;
const GIVES: &str =
    r#"printf '\000\000\000\014{"opened":2}'; printf '\000\000\000\004MJPG'; cat > "$0""#;
const FAILS: &str = r#"printf '\000\000\000\045{"ended":{"number":2,"why":"in-use"}}'"#;
const SOON: Duration = Duration::from_secs(10);

struct Room {
    signals: Signals,
    shows: AtomicBool,
    script: &'static str,
    folder: TempDir,
    lookers: Mutex<Vec<Looker>>,
    answers: AtomicBool,
}

impl Room {
    fn new(script: &'static str) -> Self {
        Self {
            signals: Signals::default(),
            shows: AtomicBool::new(true),
            script,
            folder: tempdir().unwrap(),
            lookers: Mutex::default(),
            answers: AtomicBool::new(true),
        }
    }

    fn has_lookers(&self) -> bool {
        !self.lookers.lock().unwrap().is_empty()
    }

    fn reader_ended(&self) -> bool {
        self.folder.path().join("ended").exists()
    }
}

impl House for Room {
    fn signals(&self) -> &Signals {
        &self.signals
    }

    async fn list(&self) -> List {
        made_up::list()
    }

    async fn show(&self, lookers: &[Looker]) -> bool {
        *self.lookers.lock().unwrap() = lookers.to_vec();
        self.shows.load(SeqCst)
    }

    async fn is_shown(&self) -> bool {
        if !self.answers.load(SeqCst) {
            pending::<()>().await;
        }
        self.has_lookers() && self.shows.load(SeqCst)
    }

    fn take_away(&self) {
        self.lookers.lock().unwrap().clear();
    }

    fn reader(&self) -> io::Result<Command> {
        let mut command = Command::new("sh");
        let script = format!(r#"{}; echo > "$1""#, self.script);
        let folder = self.folder.path();
        command.args(["-c", &script]);
        command.args([folder.join("heard"), folder.join("ended")]);
        Ok(command)
    }
}

struct Node(Socket);

impl Node {
    async fn meet(listener: &TcpListener) -> Self {
        let (socket, is_proved) = answer(listener, KEY).await;
        assert!(is_proved);
        let mut node = Self(socket);
        assert!(
            node.hears()
                .await
                .starts_with(r#"{"cameras":[{"id":"made-up""#)
        );
        node
    }

    async fn says(&mut self, text: &str) {
        self.0.send(Message::text(text)).await.unwrap();
    }

    async fn hears(&mut self) -> String {
        match timeout(SOON, self.0.next())
            .await
            .unwrap()
            .unwrap()
            .unwrap()
        {
            Message::Text(text) => text.to_string(),
            Message::Binary(picture) => format!("picture {}", String::from_utf8_lossy(&picture)),
            other => format!("{other:?}"),
        }
    }
}

async fn beside(room: &Room, talk: impl AsyncFnOnce(Node, TcpListener)) {
    let folder = tempdir().unwrap();
    let listener = hang(folder.path()).await;
    tokio::select! {
        () = keep(folder.path(), room) => {}
        () = async { talk(Node::meet(&listener).await, listener).await } => {}
    }
}

#[tokio::test]
async fn a_camera_opens_under_the_message_and_closes_with_its_button() {
    let room = Room::new(GIVES);
    beside(&room, async |mut node, _listener| {
        node.says(SHOW).await;
        assert_eq!(node.hears().await, r#"{"shown":1}"#);
        assert!(room.has_lookers());
        node.says(OPEN).await;
        assert_eq!(node.hears().await, r#"{"opened":2}"#);
        assert_eq!(node.hears().await, "picture MJPG");
        room.signals.stopped.notify_one();
        assert_eq!(node.hears().await, r#"{"stop":true}"#);
        assert!(room.reader_ended() && !room.has_lookers());
    })
    .await;
}

#[tokio::test]
async fn a_camera_stays_off_while_nobody_would_see_who_looks() {
    let room = Room::new(GIVES);
    let refused = r#"{"ended":{"number":2,"why":"other"}}"#;
    beside(&room, async |mut node, _listener| {
        node.says(OPEN).await;
        assert_eq!(node.hears().await, refused);
        room.shows.store(false, SeqCst);
        node.says(SHOW).await;
        assert_eq!(node.hears().await, r#"{"notShown":1}"#);
        node.says(OPEN).await;
        assert_eq!(node.hears().await, refused);
        room.shows.store(true, SeqCst);
        node.says(r#"{"show":{"number":3,"lookers":[]}}"#).await;
        node.says(OPEN).await;
        assert_eq!(node.hears().await, refused);
        assert!(!room.folder.path().join("heard").exists());
    })
    .await;
}

#[tokio::test]
async fn a_camera_closes_when_the_message_disappears() {
    let room = Room::new(GIVES);
    beside(&room, async |mut node, _listener| {
        node.says(SHOW).await;
        node.says(OPEN).await;
        while node.hears().await != "picture MJPG" {}
        room.shows.store(false, SeqCst);
        assert_eq!(node.hears().await, r#"{"notShown":1}"#);
        assert!(room.reader_ended());
    })
    .await;
}

#[tokio::test]
async fn a_camera_closes_when_nobody_can_say_whether_the_message_is_there() {
    let room = Room::new(GIVES);
    beside(&room, async |mut node, _listener| {
        node.says(SHOW).await;
        node.says(OPEN).await;
        while node.hears().await != "picture MJPG" {}
        room.answers.store(false, SeqCst);
        assert_eq!(node.hears().await, r#"{"notShown":1}"#);
        assert!(room.reader_ended() && !room.has_lookers());
    })
    .await;
}

#[tokio::test]
async fn a_camera_closes_when_the_node_is_gone() {
    let room = Room::new(GIVES);
    beside(&room, async |mut node, listener| {
        node.says(SHOW).await;
        node.says(OPEN).await;
        while node.hears().await != "picture MJPG" {}
        drop(node);
        Node::meet(&listener).await;
        assert!(room.reader_ended() && !room.has_lookers());
    })
    .await;
}

#[tokio::test]
async fn the_node_hears_why_a_camera_ended() {
    let room = Room::new(FAILS);
    beside(&room, async |mut node, _listener| {
        node.says(SHOW).await;
        assert_eq!(node.hears().await, r#"{"shown":1}"#);
        node.says(OPEN).await;
        assert_eq!(
            node.hears().await,
            r#"{"ended":{"number":2,"why":"in-use"}}"#
        );
    })
    .await;
}
