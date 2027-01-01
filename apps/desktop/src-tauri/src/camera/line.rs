use std::{
    collections::HashMap,
    future::{Future, pending},
    io,
    path::Path,
    process::Stdio,
    time::Duration,
};

use futures_util::{SinkExt, StreamExt};
use serde::Serialize;
use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    process::{Child, ChildStdin, ChildStdout, Command},
    sync::{Notify, mpsc, oneshot},
    task::JoinHandle,
    time::{interval, sleep, timeout},
};
use tokio_tungstenite::tungstenite::{self, Message};

use super::{
    bell::{Missed, Socket, ring},
    talk::{Asked, End, LARGEST, List, Looker, Said, Wish},
};
use crate::node::spawn_alone;

const AGAIN: Duration = Duration::from_secs(5);
const LOOK: Duration = Duration::from_millis(500);
const LONGEST_SENDING: Duration = Duration::from_secs(5);
const LETS_GO: Duration = Duration::from_secs(2);
const LONGEST_SHOWING: Duration = Duration::from_secs(5);
const LONGEST_ANSWER: Duration = Duration::from_secs(1);

#[derive(Default)]
pub struct Signals {
    pub changed: Notify,
    pub stopped: Notify,
}

pub trait House: Send + Sync {
    fn signals(&self) -> &Signals;
    fn list(&self) -> impl Future<Output = List> + Send;
    fn show(&self, lookers: &[Looker]) -> impl Future<Output = bool> + Send;
    fn is_shown(&self) -> impl Future<Output = bool> + Send;
    fn take_away(&self);
    fn reader(&self) -> io::Result<Command>;
}

enum Given {
    Picture(Vec<u8>),
    Said(Said),
}

struct Reader {
    camera_id: String,
    let_go: oneshot::Sender<()>,
    ended: JoinHandle<()>,
}

struct Line<'a, H: House> {
    house: &'a H,
    socket: Socket,
    told: List,
    shown: Option<u32>,
    readers: HashMap<u32, Reader>,
    given: mpsc::Sender<(u32, Given)>,
}

pub async fn keep(folder: &Path, house: &impl House) {
    let mut last = String::new();
    loop {
        let ended = match ring(folder).await {
            Ok(socket) => {
                log::info!("the node takes the cameras of this computer");
                last.clear();
                serve(socket, house).await.map_err(Missed::from)
            }
            Err(missed) => Err(missed),
        };
        if let Err(missed) = ended {
            let missed = missed.to_string();
            if missed != last {
                log::warn!("the node does not get the cameras: {missed}");
                last = missed;
            }
        }
        sleep(AGAIN).await;
    }
}

async fn serve(socket: Socket, house: &impl House) -> tungstenite::Result<()> {
    let (given, mut from_readers) = mpsc::channel(1);
    let mut line = Line {
        house,
        socket,
        told: house.list().await,
        shown: None,
        readers: HashMap::new(),
        given,
    };
    line.say(&line.told.clone()).await?;
    let mut look = interval(LOOK);
    let ended = loop {
        let went_on = tokio::select! {
            heard = line.socket.next() => match heard {
                Some(Ok(message)) => line.hear(message).await,
                Some(Err(error)) => Err(error),
                None => break Ok(()),
            },
            Some((number, given)) = from_readers.recv() => line.pass_on(number, given).await,
            () = house.signals().changed.notified() => line.tell_the_list().await,
            () = house.signals().stopped.notified() => line.stop().await,
            _ = look.tick(), if line.shown.is_some() => line.look().await,
        };
        if went_on.is_err() {
            break went_on;
        }
    };
    line.close_every_camera().await;
    ended
}

impl<H: House> Line<'_, H> {
    async fn hear(&mut self, message: Message) -> tungstenite::Result<()> {
        let Message::Text(text) = message else {
            return Ok(());
        };
        match serde_json::from_str(&text) {
            Ok(Asked::Show { lookers, .. }) if lookers.is_empty() => {
                self.close_every_camera().await;
                self.shown = None;
                self.house.take_away();
                Ok(())
            }
            Ok(Asked::Show { number, lookers }) => {
                let show = timeout(LONGEST_SHOWING, self.house.show(&lookers));
                let is_shown = show.await.unwrap_or_else(|_| {
                    log::warn!("the message about the camera did not come up in time");
                    false
                });
                if is_shown {
                    self.shown = Some(number);
                    return self.say(&Said::Shown(number)).await;
                }
                self.shown = Some(number);
                self.is_gone().await
            }
            Ok(Asked::Open(wish)) => self.open(&wish).await,
            Ok(Asked::Close(number)) => {
                if let Some(reader) = self.readers.remove(&number) {
                    reader.end().await;
                }
                Ok(())
            }
            Err(error) => {
                log::warn!("the node asks for something unknown: {error}");
                Ok(())
            }
        }
    }

    async fn open(&mut self, wish: &Wish) -> tungstenite::Result<()> {
        if self.shown.is_none() || !self.is_shown().await {
            log::warn!("a camera stays off, because nobody would see who looks");
            return self.say_ended(wish.number, End::Other).await;
        }
        let started = self.house.reader().and_then(|command| {
            let given = self.given.clone();
            Reader::start(command, wish, given)
        });
        match started {
            Ok(reader) => {
                self.readers.insert(wish.number, reader);
                Ok(())
            }
            Err(error) => {
                log::error!("the reader of a camera did not start: {error}");
                self.say_ended(wish.number, End::Other).await
            }
        }
    }

    async fn pass_on(&mut self, number: u32, given: Given) -> tungstenite::Result<()> {
        if !self.readers.contains_key(&number) {
            return Ok(());
        }
        match given {
            Given::Picture(picture) => self.send(Message::binary(picture)).await,
            Given::Said(Said::Ended { why, .. }) => self.has_ended(number, why).await,
            Given::Said(said) => {
                log::info!("a camera is on");
                self.say(&said).await
            }
        }
    }

    async fn has_ended(&mut self, number: u32, why: End) -> tungstenite::Result<()> {
        let Some(reader) = self.readers.remove(&number) else {
            return Ok(());
        };
        let is_there = self.house.list().await.has(&reader.camera_id);
        reader.end().await;
        let why = if why == End::Other && !is_there {
            End::Unplugged
        } else {
            why
        };
        log::info!("a camera ended: {why}");
        self.say_ended(number, why).await?;
        self.tell_the_list().await
    }

    async fn tell_the_list(&mut self) -> tungstenite::Result<()> {
        let list = self.house.list().await;
        if list == self.told {
            return Ok(());
        }
        self.told = list.clone();
        self.say(&list).await
    }

    async fn stop(&mut self) -> tungstenite::Result<()> {
        if self.shown.take().is_none() {
            return Ok(());
        }
        self.close_every_camera().await;
        self.house.take_away();
        self.say(&Said::Stop(true)).await
    }

    async fn is_shown(&self) -> bool {
        timeout(LONGEST_ANSWER, self.house.is_shown())
            .await
            .unwrap_or_else(|_| {
                log::warn!("nobody can say whether the message about the camera is visible");
                false
            })
    }

    async fn look(&mut self) -> tungstenite::Result<()> {
        if self.is_shown().await {
            return Ok(());
        }
        log::warn!("the message about the camera is not visible any more");
        self.is_gone().await
    }

    async fn is_gone(&mut self) -> tungstenite::Result<()> {
        self.close_every_camera().await;
        self.house.take_away();
        match self.shown.take() {
            Some(number) => self.say(&Said::NotShown(number)).await,
            None => Ok(()),
        }
    }

    async fn close_every_camera(&mut self) {
        let readers: Vec<_> = self.readers.drain().map(|(_, reader)| reader).collect();
        for reader in readers {
            reader.end().await;
        }
    }

    async fn say_ended(&mut self, number: u32, why: End) -> tungstenite::Result<()> {
        self.say(&Said::Ended { number, why }).await
    }

    async fn say(&mut self, said: &impl Serialize) -> tungstenite::Result<()> {
        let text = serde_json::to_string(said).map_err(io::Error::other)?;
        self.send(Message::text(text)).await
    }

    async fn send(&mut self, message: Message) -> tungstenite::Result<()> {
        timeout(LONGEST_SENDING, self.socket.send(message))
            .await
            .map_err(|_| io::Error::from(io::ErrorKind::TimedOut))?
    }
}

impl<H: House> Drop for Line<'_, H> {
    fn drop(&mut self) {
        self.readers.clear();
        self.house.take_away();
    }
}

impl Reader {
    fn start(
        mut command: Command,
        wish: &Wish,
        given: mpsc::Sender<(u32, Given)>,
    ) -> io::Result<Self> {
        let mut line = serde_json::to_vec(wish)?;
        line.push(b'\n');
        command
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .kill_on_drop(true);
        let mut child = spawn_alone(&mut command)?;
        let (Some(input), Some(output)) = (child.stdin.take(), child.stdout.take()) else {
            return Err(io::ErrorKind::BrokenPipe.into());
        };
        let (let_go, is_over) = oneshot::channel();
        let number = wish.number;
        let camera_id = wish.camera_id.clone();
        let ended = tokio::spawn(async move {
            let input = tokio::select! {
                _ = is_over => None,
                input = pass_on(line, input, output, number, &given) => Some(input),
            };
            drop(input);
            end(child).await;
        });
        Ok(Self {
            camera_id,
            let_go,
            ended,
        })
    }

    async fn end(self) {
        drop(self.let_go);
        if let Err(error) = self.ended.await {
            log::error!("the reader of a camera ended badly: {error}");
        }
    }
}

async fn end(mut child: Child) {
    if timeout(LETS_GO, child.wait()).await.is_err() {
        log::warn!("the reader of a camera did not stop in time and is ended");
        if let Err(error) = child.kill().await {
            log::error!("the reader of a camera could not be ended: {error}");
        }
    }
}

async fn pass_on(
    wish: Vec<u8>,
    mut input: ChildStdin,
    mut output: ChildStdout,
    number: u32,
    given: &mpsc::Sender<(u32, Given)>,
) -> ChildStdin {
    let why = match input.write_all(&wish).await {
        Ok(()) => loop {
            match next(&mut output).await {
                Ok(Given::Said(Said::Ended { why, .. })) => break why,
                Ok(next) => {
                    if given.send((number, next)).await.is_err() {
                        return input;
                    }
                }
                Err(error) => {
                    log::warn!("the reader of a camera ended: {error}");
                    break End::Other;
                }
            }
        },
        Err(error) => {
            log::warn!("the reader of a camera does not listen: {error}");
            End::Other
        }
    };
    let ended = Given::Said(Said::Ended { number, why });
    if given.send((number, ended)).await.is_ok() {
        pending::<()>().await;
    }
    input
}

async fn next(output: &mut ChildStdout) -> io::Result<Given> {
    let length = output.read_u32().await? as usize;
    if length > LARGEST {
        return Err(io::ErrorKind::InvalidData.into());
    }
    let mut next = vec![0; length];
    output.read_exact(&mut next).await?;
    if next.starts_with(b"{") {
        return Ok(Given::Said(serde_json::from_slice(&next)?));
    }
    Ok(Given::Picture(next))
}

#[cfg(unix)]
#[cfg(test)]
mod tests;
