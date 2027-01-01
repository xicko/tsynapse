use std::borrow::Cow;

use nokhwa::backends::capture::AVFoundationCaptureDevice;
use nokhwa_bindings_macos::AVCaptureDevice;
use nokhwa_core::{
    error::NokhwaError,
    traits::CaptureBackendTrait,
    types::{CameraFormat, CameraIndex, FrameFormat, RequestedFormat, RequestedFormatType},
};

use super::{End, reason};

pub const READABLE: &[FrameFormat] = &[FrameFormat::YUYV];
pub const IN_USE: &[&str] = &["Already in use"];
pub const UNPLUGGED: &[&str] = &["Device is null"];
pub const NOT_ALLOWED: &[&str] = &[];

pub struct Source(AVFoundationCaptureDevice);

impl Source {
    pub fn open(
        id: &str,
        choose: impl FnOnce(Vec<CameraFormat>) -> Vec<CameraFormat>,
    ) -> Result<(Self, CameraFormat), NokhwaError> {
        let device = AVCaptureDevice::from_id(id, None)?;
        let formats = device
            .supported_formats()
            .or_else(|_| device.active_format().map(|format| vec![format]))?;
        let index = CameraIndex::String(id.into());
        let mut last = NokhwaError::GeneralError("no format of it can be read".into());
        for format in choose(formats) {
            let exactly = RequestedFormatType::Exact(format);
            let request = RequestedFormat::with_formats(exactly, READABLE);
            match AVFoundationCaptureDevice::new(&index, request) {
                Ok(mut camera) => {
                    camera.open_stream()?;
                    return Ok((Self(camera), format));
                }
                Err(error) if reason(&error) == End::Other => last = error,
                Err(error) => return Err(error),
            }
        }
        Err(last)
    }

    pub fn look(&mut self) -> Result<Vec<u8>, NokhwaError> {
        self.0.frame_raw().map(Cow::into_owned)
    }
}
