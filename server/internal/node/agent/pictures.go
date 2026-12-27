package agent

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errNotAPicture      = nodelink.Errorf(nodelink.CodeInvalid, "only a PNG, JPEG, GIF or WebP picture can be shown")
	errPictureElsewhere = nodelink.Errorf(nodelink.CodeForbidden, "only a picture in the folder of this session can be shown. Copy it there first")
	errPictureGone      = nodelink.Errorf(nodelink.CodeNotFound, "there is no such picture")
	errPictureLarge     = nodelink.Errorf(nodelink.CodeInvalid, "a picture may have at most %d MB. Make it smaller", nodelink.PictureLimit>>20)
)

var pictureTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

var pictureFiles = &showable{
	endings: []string{".png", ".jpg", ".jpeg", ".gif", ".webp"}, atMost: nodelink.PictureLimit, check: checkPicture,
	other: errNotAPicture, elsewhere: errPictureElsewhere, gone: errPictureGone, large: errPictureLarge,
}

func checkPicture(content []byte) error {
	if !slices.Contains(pictureTypes, http.DetectContentType(content)) {
		return errNotAPicture
	}
	return nil
}

func (s *session) showPicture(ctx context.Context, asked crew.PictureAsk) (nodelink.AgentCrewAnswer, error) {
	if len(asked.Path) > addressLimit {
		return refused(errPictureGone)
	}
	content, path, err := pictureFiles.read([]string{s.directory}, asked.Path)
	if err != nil {
		return refused(err)
	}
	id, err := s.upload.send(ctx, filepath.Base(path), content)
	if err != nil {
		s.logger.Warn("a picture did not reach the hub", "session", s.id, "error", err)
		return refused(errNotSent)
	}
	return s.askHub(ctx, nodelink.ShowPicture, nodelink.AgentPictureShown{Text: asked.Text, AttachmentID: id})
}
