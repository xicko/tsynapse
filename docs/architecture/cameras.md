# The camera of a computer

The owner looks at the camera of a computer from any of their devices, live. There is no sound, nothing is recorded, and agents have no tool for it. What keeps it private is in [security.md](../security.md#the-camera-of-a-computer). The reasons are in [devices.md](../decisions/devices.md#the-camera-of-a-computer) of the decisions.

```
camera                          node                               hub                      app
Linux: V4L2        -------->    node/camera  -- camera.watch -->   cameras  -- socket -->   viewer
macOS, Windows: desktop app  -- loopback -->
```

- **On Linux the node reads the camera itself,** with V4L2. It offers cameras that give MJPEG, YUYV or NV12. A laptop camera that gives only raw data, such as the Intel IPU6, needs libcamera and is left out of the list.
- **On macOS and Windows the desktop app gives the pictures to the node.** An app has the permission for the camera there, and can show a message to the person in front of it. Without the running app the computer has no camera.
- **Each picture is a JPEG of its own.** One from the camera passes through unchanged when its size fits. The node makes any other one smaller and encodes it again.
- **The camera is opened once for up to 3 viewers,** with the smallest size that is enough for all of them. It is opened again only when somebody needs a larger one.
- **A slow connection gets fewer pictures, never old ones.** The app acknowledges what it received. The node holds back a picture while too many bytes are on their way, and tells the viewer `skipped` once.
- **A camera has a lasting name:** the one in `/dev/v4l/by-id`, or the one of its plug when two cameras have the same. The name `video0` changes after a restart.

## When a view ends

| Word | Why |
| --- | --- |
| `in-use` | another program uses the camera. Linux gives it to one program at a time, and the node never takes it away |
| `unplugged` | the camera is gone |
| `not-allowed` | the system does not let tsynapse use the camera |
| `nobody-there` | the message about the viewer cannot be shown, because nobody is logged in or another account is in front |
| `app-closed` | the desktop app is not running on macOS or Windows |
| `stopped-there` | somebody ended it at the computer |
| `too-many` | 3 devices already look |
| `left` | no device watched for 20 seconds |
| `time-over` | an hour has passed |
| `other` | everything else, such as a camera that gives no picture for 10 seconds |

Before a view begins, `POST /camera-views` answers 409 with the word in its `type`, such as `urn:tsynapse:camera:in-use`. Later the socket closes with 4004 and the word as its reason. It closes with 4001 when the same device opened the view again elsewhere.

## Between the desktop app and the node

The node writes the address `cameras` and a `token` to `node.bell` in its folder, which only its account can read. The app connects there with a WebSocket and the header `Authorization: Bearer <token>`, and without `Origin`. The newest connection counts. Text messages are JSON:

| From | Message | Meaning |
| --- | --- | --- |
| app | `{"cameras":[{"id","name","isPhone"}],"lacks":"not-allowed"}` | the list, first and after each change. `lacks` only when the system refuses |
| node | `{"show":{"number","lookers":[{"login","device"}]}}` | show the message with these viewers, in place of the last one. Without viewers, take it away |
| app | `{"shown":number}` or `{"notShown":number}` | whether the person can see it. `notShown` also later, when it is not visible any more |
| app | `{"stop":true}` | somebody pressed the button of the message |
| node | `{"open":{"number","cameraId","longestSide","framesPerSecond"}}` | open a camera. A smaller or larger picture is fine |
| app | `{"opened":number}` or `{"ended":{"number","why"}}` | it is open, or it ended with `in-use`, `unplugged`, `not-allowed` or `other` |
| node | `{"close":number}` | close this camera |

A picture is a binary message: the format in 4 letters (`MJPG`, `YUYV` or `NV12`), then the number of the opening, the width and the height, each as 4 bytes, big-endian, then the bytes of the picture without gaps between its lines. `YUYV` and `NV12` have the usual range of video, 16 to 235. The node has 5 seconds of patience for `shown` and 10 for `opened`, and it asks for a camera only after `shown`.

## Trying it without a camera

`go build -tags madeupcamera ./cmd/tsyn`, in `server`, builds a node with a moving picture and a second camera that is always in use. It writes who looks to its log and shows no message.
