//go:build linux && !madeupcamera

package camera

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/vladimirvivien/go4vl/device"
	"github.com/vladimirvivien/go4vl/v4l2"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	NeedsApp = false

	keptBuffers  = 4
	usualFrames  = 30
	openForQuery = syscall.O_RDWR | syscall.O_NONBLOCK | syscall.O_CLOEXEC
)

var (
	lastingNames = []string{"/dev/v4l/by-id", "/dev/v4l/by-path"}

	readable = []struct {
		code   v4l2.FourCCType
		format format
	}{
		{v4l2.PixelFmtMJPEG, MJPG}, {v4l2.PixelFmtJPEG, MJPG}, {v4l2.PixelFmtYUYV, YUYV}, {v4l2.PixelFmtNV12, NV12},
	}

	errNoCamera = errors.New("this camera is not on the computer")
	errNoSize   = errors.New("the camera has no size that can be read")
)

type found struct {
	camera nodelink.Camera
	path   string
}

type linuxEye struct {
	logger *slog.Logger
}

func ofThisComputer(_ *App, logger *slog.Logger) (eye, notice) {
	return linuxEye{logger: logger}, newScreenMessage(logger)
}

func (e linuxEye) List(context.Context) nodelink.CameraList {
	cameras, err := e.find()
	list := nodelink.CameraList{}
	for _, one := range cameras {
		list.Items = append(list.Items, one.camera)
	}
	if len(cameras) == 0 && err != nil {
		list.Lacks = nodelink.CameraNotAllowed
	}
	return list
}

func (e linuxEye) find() (cameras []found, forbidden error) {
	paths, err := device.GetAllDevicePaths()
	if err != nil {
		e.logger.Debug("the cameras cannot be listed", "error", err)
	}
	names := namesIn(lastingNames)
	for _, path := range paths {
		name, isCamera, err := ask(path)
		if errors.Is(err, os.ErrPermission) {
			forbidden = err
		}
		if isCamera {
			id := cmp.Or(names[path], filepath.Base(path))
			cameras = append(cameras, found{camera: nodelink.Camera{ID: id, Name: cmp.Or(name, filepath.Base(path))}, path: path})
		}
	}
	return cameras, forbidden
}

func namesIn(folders []string) map[string]string {
	names := map[string]string{}
	for _, folder := range folders {
		links, _ := os.ReadDir(folder)
		for _, link := range links {
			path, err := filepath.EvalSymlinks(filepath.Join(folder, link.Name()))
			if err == nil && names[path] == "" {
				names[path] = link.Name()
			}
		}
	}
	return names
}

func ask(path string) (name string, isCamera bool, err error) {
	opened, err := v4l2.OpenDevice(path, openForQuery, 0)
	if err != nil {
		return "", false, err
	}
	defer func() { _ = v4l2.CloseDevice(opened) }()
	about, err := v4l2.GetCapability(opened)
	if err != nil {
		return "", false, err
	}
	if can := about.GetCapabilities(); can&v4l2.CapVideoCapture == 0 || can&v4l2.CapStreaming == 0 {
		return "", false, nil
	}
	_, code := shapesOf(opened)
	return plainName(about.Card), code != 0, nil
}

func plainName(card string) string {
	name, again, isDouble := strings.Cut(card, ": ")
	if isDouble && strings.HasPrefix(name, strings.TrimSpace(again)) {
		return strings.TrimSpace(name)
	}
	return strings.TrimSpace(card)
}

func shapesOf(opened uintptr) (sizes []v4l2.FrameSizeEnum, code v4l2.FourCCType) {
	given, _ := v4l2.GetAllFormatDescriptions(opened)
	for _, wanted := range readable {
		if !slices.ContainsFunc(given, func(one v4l2.FormatDescription) bool { return one.PixelFormat == wanted.code }) {
			continue
		}
		if sizes, _ := v4l2.GetFormatFrameSizes(opened, wanted.code); len(sizes) > 0 {
			return sizes, wanted.code
		}
	}
	return nil, 0
}

type size struct {
	width, height uint32
}

func (s size) longest() int {
	return int(max(s.width, s.height))
}

func bestOf(sizes []v4l2.FrameSizeEnum, side int) size {
	var best size
	for _, one := range sizes {
		offered := size{width: one.Size.MaxWidth, height: one.Size.MaxHeight}
		if one.Type != v4l2.FrameSizeTypeDiscrete {
			offered = within(one.Size, side)
		}
		if offered.longest() > longestPictureSide {
			continue
		}
		isEnough, wasEnough := offered.longest() >= side, best.longest() >= side
		switch {
		case isEnough && !wasEnough,
			isEnough && wasEnough && offered.longest() < best.longest(),
			!isEnough && !wasEnough && offered.longest() > best.longest(),
			offered.longest() == best.longest() && isFlatter(offered, best):
			best = offered
		}
	}
	return best
}

func isFlatter(one, other size) bool {
	return min(one.width, one.height) < min(other.width, other.height)
}

func within(given v4l2.FrameSize, side int) size {
	mostWidth, mostHeight := min(given.MaxWidth, longestPictureSide), min(given.MaxHeight, longestPictureSide)
	width := stepped(uint32(min(max(side, 0), longestPictureSide)), given.MinWidth, mostWidth, given.StepWidth)
	height := stepped(width*mostHeight/max(mostWidth, 1), given.MinHeight, mostHeight, given.StepHeight)
	return size{width: width, height: height}
}

func stepped(wanted, least, most, step uint32) uint32 {
	step = max(step, 2)
	wanted = min(max(wanted, least), most)
	return min(least+(wanted-least+step-1)/step*step, most)
}

type linuxLens struct {
	device *device.Device
	path   string
	format format
	size   size
	logger *slog.Logger
}

func (e linuxEye) Open(_ context.Context, cameraID string, wanted wish) (lens, error) {
	cameras, _ := e.find()
	place := slices.IndexFunc(cameras, func(one found) bool { return one.camera.ID == cameraID })
	if place < 0 {
		return nil, endedAs(nodelink.CameraUnplugged, errNoCamera)
	}
	path := cameras[place].path
	opened, err := v4l2.OpenDevice(path, openForQuery, 0)
	if err != nil {
		return nil, asEnding(path, err)
	}
	sizes, code := shapesOf(opened)
	_ = v4l2.CloseDevice(opened)
	best := bestOf(sizes, wanted.side)
	if best.width == 0 || best.height == 0 {
		return nil, endedAs(nodelink.CameraOther, errNoSize)
	}
	camera, err := device.Open(path, device.WithBufferSize(keptBuffers), device.WithPixFormat(v4l2.PixFormat{
		Width: best.width, Height: best.height, PixelFormat: code, Field: v4l2.FieldAny,
	}))
	if err != nil {
		return nil, asEnding(path, err)
	}
	if given, err := camera.GetPixFormat(); err == nil {
		best, code = size{width: given.Width, height: given.Height}, given.PixelFormat
	}
	seen := &linuxLens{device: camera, path: path, size: best, logger: e.logger}
	for _, one := range readable {
		if one.code == code {
			seen.format = one.format
		}
	}
	if err := camera.Start(context.Background()); err != nil {
		seen.Close()
		return nil, asEnding(path, err)
	}
	return seen, nil
}

func (l *linuxLens) Gives() wish {
	return wish{side: l.size.longest(), frames: usualFrames}
}

func (l *linuxLens) Watch(ctx context.Context, see func(frame)) error {
	var failure error
	for taken, err := range l.device.Frames(ctx) {
		if err != nil {
			failure = err
			continue
		}
		see(frame{format: l.format, width: int(l.size.width), height: int(l.size.height), data: taken.Data})
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	_, _, missing := ask(l.path)
	return asEnding(l.path, cmp.Or(missing, failure, errStalled))
}

func (l *linuxLens) Close() {
	if err := l.device.Close(); err != nil {
		l.logger.Debug("a camera did not close as it should", "error", err)
	}
}

func asEnding(path string, err error) error {
	_, missing := os.Stat(path)
	switch {
	case missing != nil, errors.Is(err, syscall.ENODEV), errors.Is(err, syscall.ENXIO), errors.Is(err, os.ErrNotExist):
		return endedAs(nodelink.CameraUnplugged, err)
	case errors.Is(err, syscall.EBUSY):
		return endedAs(nodelink.CameraInUse, err)
	case errors.Is(err, os.ErrPermission):
		return endedAs(nodelink.CameraNotAllowed, err)
	default:
		return endedAs(nodelink.CameraOther, err)
	}
}
