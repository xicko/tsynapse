use std::{
    collections::{HashMap, HashSet},
    env,
    path::{Path, PathBuf},
    sync::atomic::{AtomicUsize, Ordering},
    time::Duration,
};

use serde::{Deserialize, Serialize};
use tauri::async_runtime;
use tokio::sync::{mpsc, oneshot};

use super::{
    Launch,
    child::{Output, Process},
    log::Reader,
};
use crate::error::{Error, Result};

const PATIENCE: Duration = Duration::from_secs(20);

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Wish {
    id: String,
    request: String,
    name: String,
    recipient_id: String,
    keep_seconds: Option<u64>,
    folder: Option<String>,
    group: Option<Group>,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
pub struct Group {
    key: String,
    name: String,
    count: usize,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Order {
    id: String,
    request: String,
    file_id: String,
    name: String,
    size_bytes: u64,
    sha256: String,
    folder: Option<String>,
    group: Option<Group>,
}

#[derive(Clone, Debug, PartialEq, Eq, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Progress {
    step: String,
    done_bytes: u64,
    upload_id: Option<String>,
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
enum Said<'a> {
    Begin {
        path: &'a Path,
        #[serde(flatten)]
        wish: &'a Wish,
    },
    Fetch(&'a Order),
    Forget {
        id: &'a str,
        request: &'a str,
    },
    Stop(&'a str),
}

#[derive(Deserialize)]
struct Told {
    id: String,
    progress: Option<Progress>,
    ended: Option<Ending>,
}

#[derive(Deserialize)]
struct Ending {
    way: Option<String>,
    fetched: Option<String>,
    problem: Option<String>,
}

type Outcome = Result<String>;

struct Delivery {
    launch: Launch,
    page: String,
    id: String,
    line: String,
    tell: Box<dyn Fn(Progress) + Send>,
    end: oneshot::Sender<Outcome>,
}

enum Word {
    Begin(Box<Delivery>),
    Stop(String),
    StopPage(String),
    Close(oneshot::Sender<()>),
    OpenAgain,
}

pub struct Deliveries {
    words: mpsc::UnboundedSender<Word>,
    under_way: AtomicUsize,
    fetching: AtomicUsize,
}

struct UnderWay<'a>(&'a AtomicUsize);

impl<'a> UnderWay<'a> {
    fn begin(count: &'a AtomicUsize) -> Self {
        count.fetch_add(1, Ordering::SeqCst);
        Self(count)
    }
}

impl Drop for UnderWay<'_> {
    fn drop(&mut self) {
        self.0.fetch_sub(1, Ordering::SeqCst);
    }
}

impl Order {
    pub fn alone(&self) -> Option<&str> {
        self.group.is_none().then_some(&self.name)
    }
}

impl Deliveries {
    pub fn new(binary: PathBuf) -> Self {
        let (words, said) = mpsc::unbounded_channel();
        let carrier = Carrier {
            binary,
            words: said,
            stopped: HashSet::new(),
            closed: None,
        };
        async_runtime::spawn(carrier.follow());
        Self {
            words,
            under_way: AtomicUsize::new(0),
            fetching: AtomicUsize::new(0),
        }
    }

    pub async fn deliver(
        &self,
        launch: Launch,
        page: &str,
        wish: &Wish,
        path: &Path,
        tell: impl Fn(Progress) + Send + 'static,
    ) -> Outcome {
        let _under_way = UnderWay::begin(&self.under_way);
        let said = Said::Begin { path, wish };
        self.begin(launch, page, &wish.id, &said, tell).await
    }

    pub async fn fetch(
        &self,
        launch: Launch,
        page: &str,
        order: &Order,
        tell: impl Fn(Progress) + Send + 'static,
    ) -> Outcome {
        let _fetching = UnderWay::begin(&self.fetching);
        let said = Said::Fetch(order);
        self.begin(launch, page, &order.id, &said, tell).await
    }

    pub async fn forget(&self, launch: Launch, page: &str, id: &str, request: &str) -> Outcome {
        let said = Said::Forget { id, request };
        self.begin(launch, page, id, &said, |_| {}).await
    }

    async fn begin(
        &self,
        launch: Launch,
        page: &str,
        id: &str,
        said: &Said<'_>,
        tell: impl Fn(Progress) + Send + 'static,
    ) -> Outcome {
        let line =
            serde_json::to_string(said).map_err(|error| Error::NotDelivered(error.to_string()))?;
        let (end, ended) = oneshot::channel();
        self.say(Word::Begin(Box::new(Delivery {
            launch,
            page: page.to_owned(),
            id: id.to_owned(),
            line,
            tell: Box::new(tell),
            end,
        })));
        ended
            .await
            .unwrap_or_else(|_| Err(Error::DeliveryInterrupted))
    }

    pub fn under_way(&self) -> usize {
        self.under_way.load(Ordering::SeqCst)
    }

    pub fn is_fetching(&self) -> bool {
        self.fetching.load(Ordering::SeqCst) > 0
    }

    pub fn stop(&self, id: String) {
        self.say(Word::Stop(id));
    }

    pub fn stop_page(&self, page: &str) {
        self.say(Word::StopPage(page.to_owned()));
    }

    pub async fn end(&self) {
        let (closed, is_closed) = oneshot::channel();
        self.say(Word::Close(closed));
        let _ = is_closed.await;
    }

    pub fn begin_again(&self) {
        self.say(Word::OpenAgain);
    }

    fn say(&self, word: Word) {
        if self.words.send(word).is_err() {
            log::error!("nobody carries the files of the app any more");
        }
    }
}

struct Carrier {
    binary: PathBuf,
    words: mpsc::UnboundedReceiver<Word>,
    stopped: HashSet<String>,
    closed: Option<oneshot::Sender<()>>,
}

impl Carrier {
    async fn follow(mut self) {
        let mut is_open = true;
        while let Some(word) = self.words.recv().await {
            match word {
                Word::Begin(first) if self.stopped.remove(&first.id) => drop(first),
                Word::Begin(first) if is_open => {
                    self.carry(first).await;
                    if let Some(closed) = self.closed.take() {
                        is_open = false;
                        let _ = closed.send(());
                    }
                }
                Word::Begin(late) => drop(late),
                Word::Stop(id) => drop(self.stopped.insert(id)),
                Word::StopPage(_) => {}
                Word::Close(closed) => {
                    is_open = false;
                    let _ = closed.send(());
                }
                Word::OpenAgain => is_open = true,
            }
        }
    }

    async fn carry(&mut self, first: Box<Delivery>) {
        let launch = first.launch.clone();
        let environment = launch.environment(env::vars_os(), None);
        let mut process = match Process::start(&self.binary, launch.command(), environment) {
            Ok(process) => process,
            Err(error) => {
                let _ = first.end.send(Err(Error::NotDelivered(error.to_string())));
                return;
            }
        };
        let mut reader = Reader::new(launch.command());
        let mut open = HashMap::new();
        begin(&mut process, &mut open, first).await;
        while !open.is_empty() {
            tokio::select! {
                output = process.next() => match output {
                    Output::Log(line) => drop(reader.read(&line)),
                    Output::News(line) => hear(&mut open, &line),
                    Output::Ended(status) => {
                        let reason = reader.last_words().unwrap_or(status);
                        log::warn!("the program that delivers files stopped: {reason}");
                        return;
                    }
                },
                word = self.words.recv() => match word {
                    Some(Word::Begin(next)) if self.stopped.remove(&next.id) => drop(next),
                    Some(Word::Begin(next)) if next.launch == launch => {
                        begin(&mut process, &mut open, next).await;
                    }
                    Some(Word::Begin(other)) => drop(other),
                    Some(Word::Stop(id)) if open.contains_key(&id) => {
                        stop(&mut process, &id).await;
                    }
                    Some(Word::Stop(id)) => drop(self.stopped.insert(id)),
                    Some(Word::Close(closed)) => {
                        self.closed = Some(closed);
                        break;
                    }
                    Some(Word::OpenAgain) => {}
                    Some(Word::StopPage(page)) => {
                        let its_own = open.extract_if(|_, delivery| delivery.page == page);
                        for id in its_own.map(|(id, _)| id).collect::<Vec<_>>() {
                            stop(&mut process, &id).await;
                        }
                    }
                    None => break,
                },
            }
        }
        process.stop(PATIENCE).await;
    }
}

async fn begin(
    process: &mut Process,
    open: &mut HashMap<String, Box<Delivery>>,
    delivery: Box<Delivery>,
) {
    if process.tell(&delivery.line).await {
        open.insert(delivery.id.clone(), delivery);
    }
}

async fn stop(process: &mut Process, id: &str) {
    if let Ok(line) = serde_json::to_string(&Said::Stop(id)) {
        process.tell(&line).await;
    }
}

fn hear(open: &mut HashMap<String, Box<Delivery>>, line: &str) {
    let Ok(told) = serde_json::from_str::<Told>(line) else {
        log::warn!("the program that delivers files said something unreadable");
        return;
    };
    if let (Some(progress), Some(delivery)) = (told.progress, open.get(&told.id)) {
        (delivery.tell)(progress);
    }
    if let Some(Ending {
        way,
        fetched,
        problem,
    }) = told.ended
        && let Some(delivery) = open.remove(&told.id)
    {
        let outcome = way
            .or(fetched)
            .ok_or_else(|| Error::NotDelivered(problem.unwrap_or_default()));
        let _ = delivery.end.send(outcome);
    }
}

#[cfg(test)]
mod tests;
